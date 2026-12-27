package text_test

import (
	"math"
	"strings"
	"testing"
	"unicode"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Test替换候选边界 对照逐码点模型，覆盖折叠后的宽度变化、密集假命中和分块查找的首末字节。
func Test替换候选边界(t *testing.T) {
	check := func(s, old, next string, start, n int, sensitive bool) {
		t.Helper()
		want := 替换参考(s, old, next, start, n, sensitive)
		got := text.E子文本替换(s, old, next, start, n, sensitive)
		if got != want {
			t.Fatalf("查找 %q 起点 %d 次数 %d 区分大小写 %v 得到 %q，期望 %q", old, start, n, sensitive, got, want)
		}
	}
	// 遍历全部含 ASCII 的折叠等价类，覆盖原文较短和需要跨块查找的情形。
	for r := rune(0); r < 128; r++ {
		for other := unicode.SimpleFold(r); other != r; other = unicode.SimpleFold(other) {
			for _, pad := range []int{0, 65, 513} {
				s := strings.Repeat("!", pad) + string(other) + string(r)
				check(s, string(r), "✿", 1, -1, false)
				check(s, string(other), "✿", 1, 1, false)
			}
		}
	}
	for _, size := range []int{1, 2, 3, 31, 32, 33, 63, 64, 65, 127, 128, 129} {
		pattern := strings.Repeat("a", size-1) + "B"
		s := "中" + strings.Repeat("a", size+6) + "b" + strings.ToUpper(pattern) + pattern
		for _, n := range []int{math.MinInt, -1, 1, 2, math.MaxInt} {
			check(s, pattern, "$1", 2, n, false)
			check("bbbbb"+s, pattern, "", 1, n, true)
			check("k"+strings.Repeat("K", size)+strings.Repeat("K", size), strings.Repeat("k", size), "✓", 1, n, false)
		}
	}
	check("原始数据", "\xff"+strings.Repeat("A", 1<<20), "替换", 1, 1, false)
	for _, pad := range []int{0, 1, 62, 63, 64, 65, 510, 511, 512, 513, 1023, 1024, 1025} {
		for _, word := range []string{"a", "G0", "go", "Go!", "Go好", "@Z", "[a", "A[", "B\x00", "a\xff", "KK", "sſ", "ſS", "�K", "中Ks", "Σς", "中Σ", "中�"} {
			s := "前" + strings.Repeat("!", pad) + strings.ToUpper(word) + strings.ToLower(word) + "\xff" + word
			check(s, word, "$1", 3, 1, false)
			check(s, word, "", 0, 2, false)
			check(s, word, "$1\\", math.MinInt, -1, false)
			check(s, word, ".", 1, 2, true)
		}
	}
	// 直接把标点的第 5 位也折叠会误把 @ 和反引号、[ 和 { 视为相等。
	for _, word := range []string{"@a", "a@", "[a", "a["} {
		check("\x60A{aa\x60A{"+word, word, "!", 0, -1, false)
	}
	check(strings.Repeat("每位会员，", 20)+"会员号", "会员号", "订单号", 1, 2, false)
	check(strings.Repeat("ab", 80), "aaaab", "xx", 1, -1, true)
	check(strings.Repeat("a", 600)+"\xff", strings.Repeat("a", 33)+"\xff", "", 1, 1, false)
}

// Fuzz子文本替换 用任意字节对照逐个位置解码的定义，限制模型单轮的扫描量。
func Fuzz子文本替换(f *testing.F) {
	f.Add("甲\xff\xfe�乙", "�", "?", 2, -1, false)
	f.Add("KKsſ", "ks", "$1", 0, 2, false)
	f.Add("aAaAa", "AA", "", 1, math.MinInt, false)
	f.Add("中\xff\x80", "\xff", "\x00", 2, 1, true)
	f.Add(strings.Repeat("x", 514)+"Go", "go", "$2", 1, -1, false)
	f.Add(strings.Repeat("a", 128)+"b", strings.Repeat("A", 32)+"B", "!", 1, 1, false)
	f.Fuzz(func(t *testing.T, s, old, next string, start, n int, sensitive bool) {
		if len(s) > 1024 || len(old) > 192 || len(next) > 64 {
			return
		}
		got := text.E子文本替换(s, old, next, start, n, sensitive)
		want := 替换参考(s, old, next, start, n, sensitive)
		if got != want {
			t.Fatalf("%q 查找 %q 替换 %q 起点 %d 次数 %d 区分大小写 %v，得到 %q，期望 %q", s, old, next, start, n, sensitive, got, want)
		}
	})
}
