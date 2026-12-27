package file

import (
	"strings"
	"testing"
)

// 核对分隔标记 逐字节查找最早的结束符，对照只读原文与可编辑缓冲区。
func 核对分隔标记(t *testing.T, s string) {
	t.Helper()
	raw := []byte(s)
	for _, line := range []bool{true, false} {
		a, b := byte(0), byte(26)
		if line {
			a, b = '\r', '\n'
		}
		want := 0
		for want < len(s) && s[want] != a && s[want] != b {
			want++
		}
		x, y := 分隔位置(s, line), 分隔位置(raw, line)
		if x != want || y != want || string(raw) != s {
			t.Fatalf("长度 %d，读行 %v，原文和缓冲区位置 %d/%d，预期 %d", len(s), line, x, y, want)
		}
	}
}

// Test分隔标记位置 检查首块和后续块交界处的两种标记及先后顺序。
func Test分隔标记位置(t *testing.T) {
	for _, end := range []int{0, 1, 2, 1024, 3072, 4096, 5120, 7168, 11264, 15360, 65536} {
		for delta := -2; delta <= 2; delta++ {
			if end+delta < 0 {
				continue
			}
			prefix := strings.Repeat("x", end+delta)
			for _, marks := range []string{"", "\r", "\n", "\r\n", "\n\r", "\x00", "\x1a", "\x00\x1a", "\x1a\x00", "\xff\x1a\r\x00\n"} {
				核对分隔标记(t, prefix+marks)
				核对分隔标记(t, prefix+marks+strings.Repeat("汉", 2048)+"\n\x00\r\x1a")
			}
		}
	}
}

// Fuzz分隔标记 核对任意字节流中两种读取方式的结束位置。
func Fuzz分隔标记(f *testing.F) {
	f.Add("a\x1a\x00\r\n")
	f.Add(strings.Repeat("x", 1023) + "\r\n")
	f.Add(strings.Repeat("x", 5120) + "\x1a")
	f.Fuzz(func(t *testing.T, s string) { 核对分隔标记(t, s) })
}

// Test内存分隔读后位置 检查 CR 与 LF 分处相邻块时的实际消费量，以及只读到 CR 为止的情况。
func Test内存分隔读后位置(t *testing.T) {
	for _, n := range []int{1023, 1024, 3071, 3072, 7167, 7168} {
		prefix := strings.Repeat("x", n)
		s := prefix + "\r\n" + strings.Repeat("z", 8192)
		for _, end := range []int{n, n + 1, n + 2, len(s)} {
			h := &打开项{原文: s}
			if got := 内存文本(h, s, end, true); got != prefix || h.位置 != min(end, n+2) {
				t.Fatalf("行长 %d，可读到 %d，返回 %d 字节，位置 %d", n, end, len(got), h.位置)
			}
		}
	}
}
