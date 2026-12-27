package file_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
)

// Benchmark磁盘逐行 每次打开同一份临时文件，逐行核对内容及最终位置。包含 CRLF 与 LF 交错的情况。
func Benchmark磁盘逐行(b *testing.B) {
	for _, tc := range []struct {
		name   string
		widths []int
		count  int
	}{
		{"连续短行", []int{48, 72, 60, 90}, 1024},
		{"边界短行", []int{126, 127, 128, 129}, 1024},
		{"中等行", []int{510, 840, 1430, 980}, 512},
		{"长短交替", []int{60, 4608}, 128},
		{"超长行", []int{270003}, 3},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var src strings.Builder
			lines := make([]string, tc.count)
			for i := range lines {
				width := tc.widths[i%len(tc.widths)]
				lines[i] = strings.Repeat(string(rune('A'+i%26)), width)
				src.WriteString(lines[i])
				if i%2 == 0 {
					src.WriteString("\r\n")
				} else {
					src.WriteByte('\n')
				}
			}
			path := filepath.Join(b.TempDir(), "逐行读取.txt")
			if err := os.WriteFile(path, []byte(src.String()), 0600); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(src.Len()))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				h := file.E打开文件(path, file.E读入)
				if h == 0 {
					b.Fatal("不能打开临时文件")
				}
				for j, want := range lines {
					if got := file.E读入一行(h); got != want {
						file.E关闭文件(h)
						b.Fatalf("第%d行得到 %d 字节，期望 %d", j+1, len(got), len(want))
					}
				}
				end := file.E取读写位置(h)
				file.E关闭文件(h)
				if end != src.Len() {
					b.Fatalf("位置 %d，期望 %d", end, src.Len())
				}
			}
		})
	}
}

// Benchmark磁盘行尾 重复定位到文件首读完整个短文件，核对末次读取以及再次尝试读取时的位置。
func Benchmark磁盘行尾(b *testing.B) {
	for _, tc := range []struct {
		name  string
		lines []string
		sep   string
		extra int
	}{
		{"一行后读空", []string{"单行", ""}, "\n", 2},
		{"两行无换行结尾", []string{"首", "末"}, "\r\n", 1},
		{"短文件", []string{"甲", "", "乙", "丙", "丁", ""}, "\r", 1},
		{"两百短行", strings.Split(strings.Repeat("0123456789\n", 200), "\n"), "\r\n", 1},
		{"跨块长行", []string{"笔记", strings.Repeat("页", 1744), "附录", ""}, "\n", 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			data := strings.Join(tc.lines, tc.sep)
			path := filepath.Join(b.TempDir(), "尾行.txt")
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				b.Fatal(err)
			}
			h := file.E打开文件(path, file.E读入)
			if h == 0 {
				b.Fatal("打开失败")
			}
			defer file.E关闭文件(h)
			b.ReportAllocs()
			for b.Loop() {
				if !file.E移到文件首(h) {
					b.Fatal("定位失败")
				}
				for _, want := range tc.lines {
					if file.E读入一行(h) != want {
						b.Fatal("读取错误")
					}
				}
				for i := 0; i < tc.extra; i++ {
					if file.E读入一行(h) != "" || file.E取读写位置(h) != len(data) {
						b.Fatal("文件尾位置错误")
					}
				}
			}
		})
	}
}
