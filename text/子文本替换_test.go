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
	f.Add(strings.Repeat("aaA", 173), "aA", "ab", 1, math.MinInt, false)
	f.Add(strings.Repeat("xXy", 99), "X", "!", 2, 152, false)
	f.Add("go go"+strings.Repeat("#", 253)+"GO", "go", "$1", 1, 3, false)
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

// Test连续覆盖切口 对照逐个候选的定义，在短串覆盖块的首尾检查重叠、跨块、限次和字面量替换。
func Test连续覆盖切口(t *testing.T) {
	for _, tc := range []struct {
		old, next, hit string
		sensitive      bool
	}{
		{"x", "!", "X", false}, {"@", "\xff", "@", true}, {"aA", "$1", "Aa", false},
		{"gO", "ok", "GO", false}, {"[a", "\\$", "[A", false}, {"a@", "\x00\x1a", "A@", false},
		{"é", "\xff\x80", "é", true}, {"\x80b", "AB", "\x80b", true}, {"aa", "ab", "aa", true},
	} {
		for _, cut := range []int{63, 64, 65, 254, 255, 256, 257, 510, 511, 512, 513, 1022, 1023, 1024, 1025} {
			for _, gap := range []string{"", "-", "12345678", "123456789"} {
				prefix := "首" + tc.hit + gap
				s := prefix + tc.hit + strings.Repeat("!", cut-len(tc.hit)) + strings.Repeat(tc.hit, 9) + "尾\x80"
				if tc.old == "aa" {
					s = prefix + strings.Repeat("a", cut+13)
				}
				for _, n := range []int{math.MinInt, -1, 1, 2, 3, 7, math.MaxInt} {
					want := 替换参考(s, tc.old, tc.next, 2, n, tc.sensitive)
					got := text.E子文本替换(s, tc.old, tc.next, 2, n, tc.sensitive)
					if got != want {
						t.Fatalf("子串 %q、切口 %d、间隔 %d、次数 %d，得到 %q，期望 %q", tc.old, cut, len(gap), n, got, want)
					}
				}
			}
		}
	}
}

// Test替换扩展窗口 在连续未命中后的每个窗口两侧放置大小写候选，确保首个有效位置不被跳过。
func Test替换扩展窗口(t *testing.T) {
	for _, edge := range []int{512, 512 + 2048, 512 + 2048 + 8192, 512 + 2048 + 8192*2} {
		for off := -4; off <= 4; off++ {
			for _, hit := range []string{"gO", "Go", "go", "GO"} {
				s := strings.Repeat("!", edge+off) + "xo" + hit + "gO" + strings.Repeat("-", 100)
				want := 替换参考(s, "go", "替", 1, 1, false)
				if got := text.E子文本替换(s, "go", "替", 1, 1, false); got != want {
					t.Fatalf("窗口末尾 %d、偏移 %d、匹配串 %q 的首次替换位置不正确", edge, off, hit)
				}
			}
		}
	}
}

// Test重复片段替换 对照逐个位置查找。重复段前后都可能有不同内容，原始字节可以损坏。
// 起点可能落在多字节字符中，次数可能用尽在一次批量复制的正中间。
func Test重复片段替换(t *testing.T) {
	for _, tc := range []struct{ unit, old, next string }{
		{"abc", "abc", "$1!"},
		{"aaaaa", "aaa", "aab"},
		{"ababa", "aba", "baa"},
		{"xyzAbC", "abc", "xyz"},
		{"主键、取件码", "取件码", "订单号"},
		{"\xff123\x00", "123", "\xe0\x80\xff"},
		{"\xff\xe0\x80\xff", "\xe0\x80\xff", "abc"},
		{"xAB@", "ab@", "$1\\"},
	} {
		prefix := "前." + tc.unit + tc.old + " "
		block := strings.Repeat(tc.unit, 3073/len(tc.unit)+1)
		s := prefix + block + "!" + block[:len(block)-1] + tc.old + "尾"
		for _, start := range []int{math.MinInt, 1, 2, len(prefix) + 1, len(prefix) + len(tc.unit), len(s) - 1023} {
			for _, n := range []int{math.MinInt, -1, 1, 2, 3, 4, 7, 8, 9, 127, 258, math.MaxInt} {
				for _, sensitive := range []bool{false, true} {
					got := text.E子文本替换(s, tc.old, tc.next, start, n, sensitive)
					if want := 替换参考(s, tc.old, tc.next, start, n, sensitive); got != want {
						t.Fatalf("单元 %q 查找 %q 起点 %d 次数 %d 区分大小写 %v，结果与逐个替换不符", tc.unit, tc.old, start, n, sensitive)
					}
				}
			}
		}
	}
}

// Fuzz重复片段替换 把任意字节扩展为两段重复记录，在中间插入变化，核对限次、大小写和重叠候选。
func Fuzz重复片段替换(f *testing.F) {
	f.Add("abc", "abc", "123", uint16(0), int16(-1), true)
	f.Add("ababA", "ABA", "abA", uint16(7), int16(54), false)
	f.Add("取件码", "取件码", "订单号", uint16(3), int16(251), false)
	f.Add("\xff\x80\x80", "\xff\x80\x80", "ABC", uint16(2), int16(-1), true)
	f.Fuzz(func(t *testing.T, unit, old, next string, skip uint16, count int16, sensitive bool) {
		if len(unit) == 0 || len(unit) > 96 || len(old) < 3 || len(old) > 48 || len(next) > 48 {
			return
		}
		if len(old) != len(next) {
			next = strings.Repeat("!", len(old))
		}
		record := unit + old
		block := strings.Repeat(record, 1+2048/len(record))
		s := block + "|" + unit + "\xff" + block[:len(block)-1]
		start, n := 1+int(skip)%len(block), int(count)
		got := text.E子文本替换(s, old, next, start, n, sensitive)
		if got != 替换参考(s, old, next, start, n, sensitive) {
			t.Fatalf("单元 %q 查找 %q 替换 %q 起点 %d 次数 %d 区分大小写 %v", unit, old, next, start, n, sensitive)
		}
	})
}

// Test折叠近处字节 遍历所有字节，夹在两组相邻的大小写候选前，核对借位、字宽和分块边缘。
func Test折叠近处字节(t *testing.T) {
	for _, pos := range []int{2, 7, 8, 9, 15, 16, 31, 32, 63, 64, 65, 66, 511, 512, 513} {
		left := strings.Repeat(".", pos)
		right := "hIHi" + strings.Repeat("-", 71)
		for v := range 256 {
			s := left + string([]byte{byte(v)}) + right
			expect := left + string([]byte{byte(v)}) + "!IHi" + right[4:]
			if v == 'H' || v == 'h' {
				expect = left + "!" + right
			}
			if got := text.E子文本替换(s, "h", "!", 1, 1, false); got != expect {
				t.Fatalf("偏移 %d 字节 %#x，未替换首次出现的字母", pos, v)
			}
		}
	}
}

// Test短串覆盖位型 穷举八个位置上的两种字节。重复相同块以覆盖块间相邻、重叠及末尾限次。
func Test短串覆盖位型(t *testing.T) {
	for _, tc := range []struct {
		old, next, chars string
		sensitive        bool
	}{
		{"a", "\xff", "Ab", false}, {"AB", "$1", "aB", false}, {"aa", "aA", "Ab", false},
		{"@@", "~^", "@`", false}, {"\xff\x80", "\x00a", "\xff\x80", true},
	} {
		for m := range 256 {
			var block [8]byte
			for i := range block {
				block[i] = tc.chars[m>>i&1]
			}
			s := tc.old + tc.old + strings.Repeat(string(block[:]), 9) + tc.old
			for _, n := range []int{math.MinInt, 3, 5, 9, 14, 33, math.MaxInt} {
				if got, want := text.E子文本替换(s, tc.old, tc.next, 1, n, tc.sensitive), 替换参考(s, tc.old, tc.next, 1, n, tc.sensitive); got != want {
					t.Fatalf("字节分布 %08b，查找 %q 次数 %d，得到 %q，期望 %q", m, tc.old, n, got, want)
				}
			}
		}
	}
}

// Test固定首字节替换 在首字节不参与折叠时核对跳过的前缀及原有字节起点。
func Test固定首字节替换(t *testing.T) {
	for _, lenPrefix := range []int{64, 1023, 1024, 2047, 8193} {
		for _, old := range []string{"商品ID", "[Key", "0s", "订K", "🌱Go"} {
			for _, prefix := range []string{"x", old[:1], "\xff"} {
				s := strings.Repeat(prefix, lenPrefix) + strings.ToLower(old) + "++" + strings.ToUpper(old)
				for _, start := range []int{1, 2, lenPrefix + 1, lenPrefix + 2} {
					if got, want := text.E子文本替换(s, old, "$0", start, -1, false), 替换参考(s, old, "$0", start, -1, false); got != want {
						t.Fatalf("前缀长度 %d，查找 %q 起点 %d，跳过的字节不正确", lenPrefix, old, start)
					}
				}
			}
		}
	}
}
