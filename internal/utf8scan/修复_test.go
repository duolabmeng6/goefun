package utf8scan

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestInvalidPrefix 从完整输入开始逐码点走到切口，核对位置和所有损坏位。
func TestInvalidPrefix(t *testing.T) {
	r := rand.New(rand.NewSource(398))
	var buf [132]byte
	for length := 0; length <= len(buf); length++ {
		for range 100 {
			r.Read(buf[:length])
			s := string(buf[:length])
			n, mask := InvalidPrefix(s)
			if length < 32 || 短块掩码 == nil && length < 67 {
				if n != 0 || mask != 0 {
					t.Fatalf("未启用时返回 %d/%x", n, mask)
				}
				continue
			}
			i, want := 0, uint64(0)
			for i < n {
				r, width := utf8.DecodeRuneInString(s[i:])
				if width == 1 && r == utf8.RuneError {
					want |= 1 << i
				}
				i += width
			}
			if n < min(length, 61) || n > min(length, 64) || i != n || mask != want {
				t.Fatalf("输入 %x，切口 %d/%d，损坏位 %x/%x", s, n, i, mask, want)
			}
		}
	}
}

// 核对损坏掩码 按标准库返回的宽度判断替代字符是否由单个非法字节产生。
func 核对损坏掩码(t *testing.T, s string) {
	t.Helper()
	var want uint64
	for i := 0; i < 64; {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			want |= 1 << i
		}
		i += n
	}
	if got := 损坏掩码(s[:67]); got != want {
		t.Fatalf("输入 %x，损坏掩码 %016x，期望 %016x", s[:67], got, want)
	}
}

// Test通用损坏掩码 让完整或残缺的序列经过每个字节位置，覆盖末尾的三个后继字节。
func Test通用损坏掩码(t *testing.T) {
	for _, part := range []string{"a", "\ufffd", "\x80", "\xc1\xbf", "\xc2\x80", "\xe0\x9f\x8f", "\xe0\xa0\x80", "\xed\xa0\x80", "\xed\x9f\xbf", "\xf0\x8f\x80\x80", "\xf0\x90\x80\x80", "\xf4\x8f\xbf\xbf", "\xf4\x90\x80\x80", "\xff\xc2", "💡"} {
		for i := 0; i < 64; i++ {
			核对损坏掩码(t, strings.Repeat("b", i)+part+strings.Repeat("\x80", 67))
		}
	}
	src := rand.New(rand.NewSource(319))
	var block [67]byte
	for range 16384 {
		src.Read(block[:])
		核对损坏掩码(t, string(block[:]))
	}
}

// Fuzz通用损坏掩码 以任意字节填充 67 字节的完整窗口。
func Fuzz通用损坏掩码(f *testing.F) {
	f.Add(strings.Repeat("京\xff", 16) + "💡")
	f.Add(strings.Repeat("b", 63) + "\xf4\x8f\xbf\xbf")
	f.Add("\xc2\xff\xe0\x80\x80\x00")
	f.Fuzz(func(t *testing.T, src string) {
		var b [67]byte
		copy(b[:], src)
		核对损坏掩码(t, string(b[:]))
	})
}
