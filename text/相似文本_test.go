package text_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// 相似参考 先试最长的连续片段，再按两串各自的起点先后取首个匹配。
func 相似参考(a, b string) int {
	for n := len(a); n > 0; n-- {
		for i := 0; i <= len(a)-n; i++ {
			if j := strings.Index(b, a[i:i+n]); j >= 0 {
				return n + 相似参考(a[:i], b[:j]) + 相似参考(a[i+n:], b[j+n:])
			}
		}
	}
	return 0
}

// Test相似文本属性 检查并列顺序、字节计数及百分比的写入条件。
func Test相似文本属性(t *testing.T) {
	check := func(a, b string, want int) {
		t.Helper()
		p, ratio := -1.0, -1.0
		if len(a)+len(b) > 0 {
			ratio = float64(want) * 200 / float64(len(a)+len(b))
		}
		if n := text.E文本相似文本(a, b, &p); n != want || p != ratio {
			t.Fatalf("%q 和 %q 得到 %d 字节、%v%%，期望 %d 字节、%v%%", a, b, n, p, want, ratio)
		}
		if n := text.E文本相似文本(a, b, nil); n != want {
			t.Fatalf("%q 和 %q 省略百分比后得到 %d 字节，期望 %d", a, b, n, want)
		}
	}
	for _, tc := range []struct {
		a, b string
		n    int
	}{
		{"aba", "babba", 3}, {"babba", "aba", 2}, {"aa", "aba", 2}, {"甲", "申", 2},
		{"\xff\x00\xfe", "\xff\x01\xfe", 2}, {"123xx456", "123yy456", 6},
	} {
		check(tc.a, tc.b, tc.n)
	}
	words := []string{""}
	for n := 0; n < 6; n++ {
		for _, s := range words[len(words)/2:] {
			words = append(words, s+"a", s+"b")
		}
	}
	for _, a := range words {
		for _, b := range words {
			check(a, b, 相似参考(a, b))
		}
	}
}
