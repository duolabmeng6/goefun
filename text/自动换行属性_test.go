package text_test

import (
	"math"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// 按词换行 从每行的单词列表逐个拼出参考结果，保留空单词和原行边界。
func 按词换行(s string, width int, sep string) string {
	if width <= 0 {
		return s
	}
	if sep == "" {
		sep = "\n"
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		words := strings.Split(line, " ")
		n := len(words[0])
		for j := 1; j < len(words); j++ {
			word := words[j]
			if n > 0 && n+1+len(word) > width {
				words[j] = sep + word
				n = len(word)
			} else {
				words[j] = " " + word
				n += 1 + len(word)
			}
		}
		lines[i] = strings.Join(words, "")
	}
	return strings.Join(lines, "\n")
}

// Test自动换行属性 对照首尾空格、连续空格、原有换行、超长词和按字节计算的宽度。
func Test自动换行属性(t *testing.T) {
	for _, s := range []string{"", " ", "   ", " 甲  乙 \n", "a b c", "一句超长的中文\n第二句", "\n\n\n", "a\tb  c\r\nd\r e", "a\x00 \xff\x80 \xe2\x82", "  a b    \n  \n🌱 繁體字  "} {
		for _, width := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, 5, 6, 7, 9, len(s), math.MaxInt} {
			for _, sep := range []string{"", " ", "\n", "\r\n", " | ", "结束", "\xff\x00"} {
				want := 按词换行(s, width, sep)
				if got := text.E文本自动换行(s, width, sep); got != want {
					t.Fatalf("原文 %q 宽度 %d 分隔 %q 得到 %q，期望 %q", s, width, sep, got, want)
				}
			}
		}
	}
}

// Fuzz自动换行 对照按词拼接的结果，不把插入的分隔符计入下一段宽度。
func Fuzz自动换行(f *testing.F) {
	f.Add("  长词  a b   c\r\n  尾  ", 4, "::::")
	f.Add("a \xff 🌳  B", 1, "")
	f.Fuzz(func(t *testing.T, s string, width int, sep string) {
		if len(s) > 4096 || len(sep) > 32 {
			return
		}
		if got, want := text.E文本自动换行(s, width, sep), 按词换行(s, width, sep); got != want {
			t.Fatalf("原文 %q 宽度 %d 分隔 %q 得到 %q，期望 %q", s, width, sep, got, want)
		}
	})
}

// Benchmark自动换行 核对短句、单个长词、混合文本、连续空格和不同长度的分隔符。
func Benchmark自动换行(b *testing.B) {
	for _, tc := range []struct {
		name, s string
		width   int
		sep     string
	}{
		{"短句", "one two", 4, "/"},
		{"短句无需换行", "西湖 取件提示", 32, ""},
		{"单个长词", strings.Repeat("新工作日", 4096), 32, ""},
		{"长段", strings.Repeat("Go is easy to learn. ", 4096), 60, ""},
		{"中英混排", strings.Repeat("商品编号 A33 数量 5 价格 18.90\r\n", 2048), 18, "\r\n"},
		{"已有短行", strings.Repeat("今天 18:00\n", 4096), 70, ""},
		{"重复空格", strings.Repeat("  甲  乙  丙   ", 4096), 11, " | "},
		{"长分隔符", strings.Repeat("a b ", 4096), 1, "<br/>"},
	} {
		want := 按词换行(tc.s, tc.width, tc.sep)
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E文本自动换行(tc.s, tc.width, tc.sep)
			}
			if got != want {
				b.Fatal("换行结果不符")
			}
		})
	}
}
