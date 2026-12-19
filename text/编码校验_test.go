package text

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Test编码修复属性 按标准库逐个解码，核对跨段损坏字节数、保留片段和覆盖结果。
func Test编码修复属性(t *testing.T) {
	check := func(s string) {
		t.Helper()
		want := string([]rune(s))
		bad := (len(want) - len(s)) / 2
		核对整块计数(t, s, bad)
		if n := 损坏字节数(s); n != bad || 有效编码(s) != utf8.ValidString(s) {
			t.Fatalf("%d 字节，损坏 %d，期望 %d", len(s), n, bad)
		}
		if E文本删左边("甲"+s, 1) != want || E文本替换("甲"+s, 0, 1, "X") != "X"+want || E文本替换(s+"尾", utf8.RuneCountInString(s), 1, "X") != want+"X" {
			t.Fatalf("%d 字节，损坏 %d，处理后内容不同", len(s), bad)
		}
	}
	for _, v := range []string{"", "\xc2", "\xc0\x80", "\xc1\xbf", "\xff\xfe", "\x80\x80\x80", "U+FFFD�", "🌱", "\xed\xa0\x80", "\xf4\x90\x80\x80"} {
		check(v)
		for _, n := range []int{256, 320, 4032, 4096, 4099, 5120, 8192} {
			for i := -4; i <= 4; i++ {
				check("\xff" + strings.Repeat("A", n+i-1) + v + "🍀�\x80")
			}
		}
	}
	for _, n := range []int{63, 64, 65, 126, 128, 160} {
		check(strings.Repeat("🌱", n*16) + "END")
	}
	check(strings.Repeat("A", 66))
	check(strings.Repeat("A", 67))
	check(strings.Repeat("A", 63) + "🌱")
	check(strings.Repeat("A", (1<<20)-1) + "🌱\xff" + strings.Repeat("B", 59) + "�\x80")
	for _, s := range []string{strings.Repeat("\xff", 8192), strings.Repeat("甲", 3400) + "\x80\xff", "\xff" + strings.Repeat("a", 254) + "🌱", strings.Repeat("A", (1<<20)-1) + "🌱\x80"} {
		check(s)
	}
}

// 核对整块计数 按首字节归属累加有效编码宽度，验证跨块差值与尾部损坏数之和。
func 核对整块计数(t *testing.T, s string, want int) {
	t.Helper()
	offset := 0
	diff, tail := 整块计数(s, func(part string, n int) int {
		if n <= 0 || n%64 != 0 || n > 1<<20 || n+3 > len(part) || part != s[offset:] {
			t.Fatalf("%d 字节，偏移 %d，余下 %d 字节，批长 %d 不合法", len(s), offset, len(part), n)
		}
		offset += n
		valid := 0
		for i := 0; i < n; {
			r, width := utf8.DecodeRuneInString(part[i:])
			if r != utf8.RuneError || width != 1 {
				valid += width
			}
			i += width
		}
		return valid
	})
	if tail != s[offset:] || len(tail) >= 67 {
		t.Fatalf("%d 字节，已处理 %d 字节，尾部 %d 字节不符", len(s), offset, len(tail))
	}
	if got := diff + 损坏字节数(tail); got != want {
		t.Fatalf("%d 字节，整块差值 %d，合计损坏 %d，期望 %d", len(s), diff, got, want)
	}
}
