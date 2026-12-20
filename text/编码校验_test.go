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
