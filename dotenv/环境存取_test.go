package dotenv_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dotenv"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// E加载环境变量 使用同一组配置检查文件加载和纯文本解析的不同副作用。
var E加载环境变量 = struct {
	从文件     func(string) bool
	从内容到map func(string) (map[string]string, error)
}{dotenv.E加载环境变量_从文件, dotenv.E加载环境变量_从内容到map}

// TestE加载环境变量_从文件 确认 dotenv 文件不会覆盖已有值。
func TestE加载环境变量_从文件(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "原值")
	file := filepath.Join(t.TempDir(), "app.env")
	testcheck.NoError(t, os.WriteFile(file, []byte("GOEFUN_TEST_KEY=新值"), 0600))
	testcheck.Requiref(t, E加载环境变量.从文件(file) && os.Getenv("GOEFUN_TEST_KEY") == "原值", "已存在的变量被覆盖")
}

// TestE加载环境变量_从内容到map 验证解析结果与进程环境相互独立。
func TestE加载环境变量_从内容到map(t *testing.T) {
	t.Setenv("GOEFUN_TEST_KEY", "原值")
	m, err := E加载环境变量.从内容到map("GOEFUN_TEST_KEY=新值")
	if err != nil || m["GOEFUN_TEST_KEY"] != "新值" || os.Getenv("GOEFUN_TEST_KEY") != "原值" {
		t.Fatalf("配置 %v，错误 %v", m, err)
	}
}
