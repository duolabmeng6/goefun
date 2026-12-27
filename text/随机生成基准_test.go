package text_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/random"
	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark随机生成 使用固定种子，分别测量数字、字母、混合字符和单个姓氏。
func Benchmark随机生成(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, tc := range []struct {
		name     string
		n        int
		run      func(int) string
		alphabet string
	}{
		{"数字1", 1, text.E文本取随机数字, "0123456789"},
		{"数字6", 6, text.E文本取随机数字, "0123456789"},
		{"大写16", 16, func(n int) string { return text.E文本取随机字母(n, 1) }, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"混合32", 32, text.E文本取随机字母和数字, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"混合65", 65, text.E文本取随机字母和数字, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"混合4096", 4096, text.E文本取随机字母和数字, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"姓氏", 1, func(int) string { return text.E文本取随机姓氏() }, ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			random.E置随机数种子(2067)
			var got string
			for b.Loop() {
				got = tc.run(tc.n)
			}
			if utf8.RuneCountInString(got) != tc.n {
				b.Fatal("长度错误")
			}
			if tc.alphabet != "" {
				for _, c := range got {
					if !strings.ContainsRune(tc.alphabet, c) {
						b.Fatal("字符不在表内")
					}
				}
			}
		})
	}
}
