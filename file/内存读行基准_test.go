package file_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark内存逐行 对照不同换行格式下的连续短行、较长行及无换行的末行。
func Benchmark内存逐行(b *testing.B) {
	for _, tc := range []struct {
		name, sep string
		width, n  int
	}{
		{"单回车", "\r", 26, 1024}, {"单换行", "\n", 26, 1024}, {"双字节", "\r\n", 26, 1024}, {"空行", "\r\n", 0, 1024},
		{"一百字节", "\r\n", 100, 512}, {"两百字节", "\n", 200, 512}, {"五百字节", "\r", 500, 256}, {"中等长度", "\n", 2571, 64},
		{"回车跨块", "\r", 1024, 128}, {"回车中长行", "\r", 2048, 96},
		{"长行", "\r\n", 32760, 6}, {"无换行", "", 213001, 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			h := file.E打开内存文件()
			defer file.E关闭文件(h)
			line := strings.Repeat("x", tc.width)
			s := strings.Repeat(line+tc.sep, tc.n)
			if !file.E写出文本(h, s) {
				b.Fatal("写入失败")
			}
			for b.Loop() {
				file.E移到文件首(h)
				for range tc.n {
					if file.E读入一行(h) != line {
						b.Fatal("读行错误")
					}
				}
			}
			if file.E取读写位置(h) != len(s) {
				b.Fatal("结束位置错误")
			}
		})
	}
}
