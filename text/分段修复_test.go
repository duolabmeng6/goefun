package text

import (
	"math/rand"
	"strings"
	"testing"
)

// 核对分段修复 使用各段独立的码点数组作为参考，检查切口两侧的字节未被合并。
func 核对分段修复(t *testing.T, first, last string) {
	t.Helper()
	a, b := string([]rune(first)), string([]rune(last))
	bad := (len(a) - len(first) + len(b) - len(last)) / 2
	if got := 修复码点(bad, first, last); got != a+b {
		t.Fatalf("两段分别为 %x 和 %x，修复结果不符", first, last)
	}
}

// Test分段修复属性 覆盖所有单个连续损坏区间、跨块合法码点、截断、原有替代字符与不规则多段损坏。
func Test分段修复属性(t *testing.T) {
	for start := 0; start < 64; start++ {
		for end := start + 1; end <= 64; end++ {
			s := strings.Repeat("a", start) + strings.Repeat("\xff", end-start) + strings.Repeat("a", 64-end)
			核对分段修复(t, s, "")
			核对分段修复(t, s+"\xc2", "\x80"+s)
		}
	}
	for i := 0; i <= 68; i++ {
		for _, s := range []string{"¢", "京", "🌏", "�", "\xe4\x80", "\xf4\x90\x80\x80", strings.Repeat("\x80", 70)} {
			核对分段修复(t, strings.Repeat("a", i)+s+strings.Repeat("🌏", 24)+"\xff", s)
		}
	}
	r := rand.New(rand.NewSource(8801))
	buf := make([]byte, 8193)
	for range 256 {
		r.Read(buf)
		i := r.Intn(len(buf) + 1)
		核对分段修复(t, string(buf[:i]), string(buf[i:]))
	}
}

// Fuzz分段修复 任意切口不改变每段单独解码时的结果。
func Fuzz分段修复(f *testing.F) {
	f.Add("甲\xe4", "\xb8\xad")
	f.Add(strings.Repeat("\xff", 64), strings.Repeat("京", 21)+"🌏")
	f.Add(strings.Repeat("a", 62)+"🌏\xff", "")
	f.Fuzz(func(t *testing.T, a, b string) {
		if len(a)+len(b) <= 65536 {
			核对分段修复(t, a, b)
		}
	})
}
