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
	check(strings.Repeat("A", 256) + "END")
	check(strings.Repeat("A", 256) + "🌱" + strings.Repeat("B", 63))
	check(strings.Repeat("A", 63) + "🌱")
	check(strings.Repeat("A", 318) + "\U0010ffff")
	check(strings.Repeat("A", 319) + "\U0010ffff")
	check(strings.Repeat("A", (1<<20)-1) + "🌱\xff" + strings.Repeat("B", 59) + "�\x80")
	for _, s := range []string{strings.Repeat("\xff", 8192), strings.Repeat("甲", 3400) + "\x80\xff", "\xff" + strings.Repeat("a", 254) + "🌱", strings.Repeat("A", (1<<20)-1) + "🌱\x80"} {
		check(s)
	}
}

// 核对整块计数 用标准库按首字节归属分别统计续字节和合法起点，在所有平台核对跨批计数。
func 核对整块计数(t *testing.T, s string, wantBad int) {
	t.Helper()
	offset := 0
	count, bad := 截取计数(s, func(part string, n int) uint64 {
		if n <= 0 || n%64 != 0 || n > 1<<20 || n+3 > len(part) || part != s[offset:] {
			t.Fatalf("%d 字节，偏移 %d，余下 %d 字节，批长 %d 不合法", len(s), offset, len(part), n)
		}
		offset += n
		var extra, valid uint64
		for i := 0; i < n; {
			r, width := utf8.DecodeRuneInString(part[i:])
			extra += uint64(width - 1)
			if r != utf8.RuneError || width != 1 {
				valid++
			}
			i += width
		}
		pair := valid<<32 | extra
		if 续字节数 != nil {
			if got := 续字节数(part, n); got != extra {
				t.Fatalf("%d 字节，续字节 %d，期望 %d", n, got, extra)
			}
			if got := 起点及续字节数(part, n); got != pair {
				t.Fatalf("%d 字节，续字节 %d，合法起点 %d，期望 %d、%d", n, uint32(got), got>>32, extra, valid)
			}
		}
		return pair
	})
	if len(s)-offset >= 67 {
		t.Fatalf("%d 字节，已处理 %d 字节，仍有整块未处理", len(s), offset)
	}
	if want := utf8.RuneCountInString(s); count != want || bad != wantBad {
		t.Fatalf("%d 字节，码点 %d，损坏 %d，期望 %d、%d", len(s), count, bad, want, wantBad)
	}
}
