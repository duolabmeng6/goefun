package utf8scan

import (
	"math/rand"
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
			if 短块掩码 == nil || length < 32 {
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
