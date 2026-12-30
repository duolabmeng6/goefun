package logging

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Benchmark日志备份 记录写盘、命名、过期清理和压缩的总开销。最后解压各份备份核对内容。
func Benchmark日志备份(b *testing.B) {
	for _, lines := range []int{1, 1024, 16384} {
		b.Run(fmt.Sprintf("%d行", lines), func(b *testing.B) {
			dir := b.TempDir()
			path := filepath.Join(dir, "sales.log")
			var log bytes.Buffer
			for i := range lines {
				fmt.Fprintf(&log, "2026-12-30T09:10:11.123Z INFO 收银台 订单=%08d 状态=已收款\n", i)
			}
			data := log.Bytes()
			for b.Loop() {
				testcheck.NoError(b, os.WriteFile(path, data, 0600))
				testcheck.NoError(b, rotate(path))
				tidyLogs(path)
			}
			files, err := os.ReadDir(dir)
			testcheck.NoError(b, err)
			testcheck.Equal(b, len(files), min(3, b.N))
			for _, file := range files {
				if filepath.Ext(file.Name()) != ".gz" || readLog(b, filepath.Join(dir, file.Name())) != log.String() {
					b.Fatalf("备份内容不符 %s", file.Name())
				}
			}
		})
	}
}
