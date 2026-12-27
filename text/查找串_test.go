package text

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf8"
)

// Test查找串解码条件 对照标准库逐码点查找。覆盖短块末尾损坏、合法的替代字符、不同首字节和跨块序列。
func Test查找串解码条件(t *testing.T) {
	check := func(s string) {
		t.Helper()
		if got, want := 查找串需解码(s), strings.ContainsRune(s, utf8.RuneError); got != want {
			t.Fatalf("查找串 %x 得到 %v，期望 %v", s, got, want)
		}
	}
	for _, n := range []int{0, 1, 2, 4, 5, 6, 7, 8, 9, 14, 15, 16, 57, 58, 59, 60, 61, 62, 63, 64, 65, 127, 254, 255, 256, 257, 4096} {
		prefix := strings.Repeat("京", n/3) + strings.Repeat("x", n%3)
		for _, tail := range []string{"", "a", "城", "😀", "�", "\xc0\x80", "\xed\xa0\x80", "\xe0\x9f\xbf", "\xef\xbf", "\xe4\x80\x80", "\xf4\x90\x80\x80", "\xff"} {
			check(prefix + tail)
			check(prefix + tail + "ab")
			check(tail + prefix + "北京")
		}
	}
	data := []byte("甲乙花市")
	for i := 0; i < 1<<16; i++ {
		binary.BigEndian.PutUint16(data[6:], uint16(i))
		check(string(data))
		check(string(data[:8]))
	}
}

// Fuzz查找串解码 任何输入都要与逐码点检测 U+FFFD 一致。
func Fuzz查找串解码(f *testing.F) {
	f.Add("甲乙\xef\xbf\xbd")
	f.Add(strings.Repeat("🌱", 64) + "\xff")
	f.Add(strings.Repeat("界", 20) + "\xe1\x80")
	f.Fuzz(func(t *testing.T, s string) {
		if 查找串需解码(s) != strings.ContainsRune(s, utf8.RuneError) {
			t.Fatalf("查找串解码条件不同，长度 %d", len(s))
		}
	})
}
