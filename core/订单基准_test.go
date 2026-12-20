package core_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark订单 从 1,024 条中文订单中提取取件码。计时包含逐项核对，文件场景每次重新打开文件。
func Benchmark订单(b *testing.B) {
	codes := make([]string, 1024)
	lines := make([]string, len(codes))
	for i := range lines {
		codes[i] = fmt.Sprintf("%06d", (i*391+17)%1000000)
		lines[i] = fmt.Sprintf("订单 %d | 青禾书店 %d 号柜 | 取件码=%s | 到店自取", i+1, i%32+1, codes[i])
	}
	data := strings.Join(lines, "\r\n")
	path := filepath.Join(b.TempDir(), "订单.txt")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		b.Fatal(err)
	}
	check := func(b *testing.B, i int, line string) {
		pos := core.E寻找文本(line, "取件码=", 1, false)
		if pos < 1 || core.E取文本中间(line, int64(pos-1+4), 6) != codes[i] {
			b.Fatalf("第 %d 条取件码错误", i+1)
		}
	}
	b.Run("字段", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for j, line := range lines {
				check(b, j, line)
			}
		}
	})
	b.Run("整读", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			rows := core.E分割文本(core.E读入文本(path), "\r\n")
			if len(rows) != len(lines) {
				b.Fatalf("读到 %d 条订单", len(rows))
			}
			for j, line := range rows {
				check(b, j, line)
			}
		}
	})
	read := func(b *testing.B) {
		h := core.E打开文件(path, core.E读入)
		if h == 0 {
			b.Fatal("打开文件失败")
		}
		defer core.E关闭文件(h)
		for j := range lines {
			check(b, j, core.E读入一行(h))
		}
		if end := core.E取读写位置(h); end != len(data) {
			b.Fatalf("只读到 %d 字节", end)
		}
	}
	b.Run("逐行", func(b *testing.B) {
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			read(b)
		}
	})
}
