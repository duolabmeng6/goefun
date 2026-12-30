package logging_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/logging"
)

// Test日志调用位置属性 对各文件阈值检查来源行、字段及警告堆栈，避免记录日志包装函数的位置。
func Test日志调用位置属性(t *testing.T) {
	defer zap.ReplaceGlobals(zap.L())
	for _, level := range []string{"debug", "info", "error", "other"} {
		path := filepath.Join(t.TempDir(), "日志")
		log := logging.New日志类(path, level)
		lines := map[string]int{}
		_, _, line, _ := runtime.Caller(0)
		log.Log("访问", "编号", 1)
		lines["访问"] = line + 1
		_, _, line, _ = runtime.Caller(0)
		log.E信息日志("信息", "编号", 2)
		lines["信息"] = line + 1
		_, _, line, _ = runtime.Caller(0)
		log.E警告日志("提醒", "编号", 3)
		lines["提醒"] = line + 1
		_, _, line, _ = runtime.Caller(0)
		log.E错误日志("失败", "编号", 4)
		lines["失败"] = line + 1
		file, err := os.Open(path)
		testcheck.NoError(t, err)
		scan := bufio.NewScanner(file)
		count := 0
		for scan.Scan() {
			var record struct {
				Msg        string
				Level      string
				Caller     string
				Stacktrace string
				N          int `json:"编号"`
			}
			testcheck.NoError(t, json.Unmarshal(scan.Bytes(), &record))
			count++
			want := count
			if level == "error" {
				want = 4
			}
			if record.N != want || record.Level != []string{"", "INFO", "INFO", "WARN", "ERROR"}[want] || (record.Stacktrace != "") != (want >= 3) {
				t.Fatalf("阈值 %s，第 %d 行级别或字段异常 %s", level, count, record.Level)
			}
			if !strings.HasSuffix(record.Caller, fmt.Sprintf("调用位置属性_test.go:%d", lines[record.Msg])) {
				t.Fatalf("记录的调用位置 %s，期望第 %d 行", record.Caller, lines[record.Msg])
			}
		}
		file.Close()
		if scan.Err() != nil || level == "error" && count != 1 || level != "error" && count != 4 {
			t.Fatalf("阈值 %s，行数 %d，错误 %v", level, count, scan.Err())
		}
	}
}
