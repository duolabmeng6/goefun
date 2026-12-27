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

// Test相似文本分段属性 验证分散修改、同长并列、跨分组共同前缀和单侧未出现的反例。
func Test相似文本分段属性(t *testing.T) {
	check := func(a, b string, want int) {
		t.Helper()
		ratio := -1.0
		if got := text.E文本相似文本(a, b, &ratio); got != want || ratio != float64(want)*200/float64(len(a)+len(b)) {
			t.Fatalf("比较 %q 和 %q 得到 %d 字节、%v%%，期望 %d 字节", a, b, got, ratio, want)
		}
	}
	for _, n := range []int{0, 27, 28, 29, 92, 128} {
		a := "abaa" + strings.Repeat("x", n)
		b := "aaaa" + strings.Repeat("y", n)
		check(a, b, 2)
		check(b, a, 2)
	}
	for _, n := range []int{1, 31, 32, 33, 63, 64, 65, 95, 96, 97, 128, 1024} {
		a := strings.Repeat("ab\x00a\xff", n)
		b := strings.Repeat("ab\x00a\x80", n)
		check(a, b, 4*n)
		check(a, a[1:]+"!", len(a)-1)
		check(a, "!"+a[:len(a)-1], len(a)-1)
		check(a, "!"+a[1:], len(a)-1)
		check(a, a[:len(a)-1]+"!", len(a)-1)
		check(a, "前"+a+"后", len(a))
	}
}

// Fuzz相似文本 检查任意字节和两个方向的并列顺序，限制穷举参考算法的输入长度。
func Fuzz相似文本(f *testing.F) {
	f.Add("aba", "babba")
	f.Add("abaa"+strings.Repeat("x", 32), "aaaa"+strings.Repeat("y", 32))
	f.Add(strings.Repeat("12Aa", 24), strings.Repeat("12Aa", 20)+"1b2a")
	f.Add(strings.Repeat("甲", 33), strings.Repeat("申", 33))
	f.Add("\xff\x00", "\x00\xfe")
	f.Fuzz(func(t *testing.T, a, b string) {
		if len(a) > 144 || len(b) > 144 {
			return
		}
		if got, want := text.E文本相似文本(a, b, nil), 相似参考(a, b); got != want {
			t.Fatalf("%q 和 %q 得到 %d 字节，期望 %d", a, b, got, want)
		}
	})
}
