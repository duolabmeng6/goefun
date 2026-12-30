package text_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/text"
)

// 核对分割 对照标准库的非重叠匹配、空片段、容量和原始字节。
func 核对分割(t *testing.T, s, sep string) {
	t.Helper()
	got, want := text.E分割文本(s, sep), strings.Split(s, sep)
	if !slices.Equal(got, want) || cap(got) != cap(want) || (got == nil) != (want == nil) {
		t.Fatalf("长度 %d，分隔串 %q，得到 %d/%d 项，期望 %d/%d 项", len(s), sep, len(got), cap(got), len(want), cap(want))
	}
	testcheck.Requiref(t, strings.Join(got, sep) == s, "重新连接后字节改变")
}

// Test分割文本属性 检查起止分隔串、重叠候选、长度阈值和位置表满前后的余串。
func Test分割文本属性(t *testing.T) {
	for _, sep := range []string{"", ":", "::", "\r\n", "aa", "aba", "好", "\x80\xff", strings.Repeat("x", 65)} {
		核对分割(t, "", sep)
		for _, n := range []int{0, 1, 126, 127, 128, 129, 1023, 1024, 1025, 2049} {
			核对分割(t, strings.Repeat("a", n), sep)
			核对分割(t, strings.Repeat(sep, n), sep)
			核对分割(t, strings.Repeat("x"+sep, n)+"\xff", sep)
		}
	}
	for _, sep := range []string{"aa", "ba", "\r\n", "\x00\x80"} {
		for _, n := range []int{1, 1023, 1024, 1025} {
			prefix := strings.Repeat(sep, n)
			// 首个末字节候选不符，之后仍可能有完整的分隔符。
			核对分割(t, prefix+"!"+sep[1:]+sep+sep[:1], sep)
			核对分割(t, prefix+strings.Repeat("A", 65537)+sep, sep)
		}
	}
}

// Fuzz分割文本 逐字节核对任意输入与分隔串，并主动构造能触发多次匹配的长串。
func Fuzz分割文本(f *testing.F) {
	f.Add("a", "aa")
	f.Add("甲\xff", "\xe7\x94")
	f.Add("🌱", "")
	f.Add("\n\r\n", "\r\n")
	f.Add("||末尾|", "||")
	f.Fuzz(func(t *testing.T, s, sep string) {
		核对分割(t, s, sep)
		if len(s) <= 128 && len(sep) >= 2 && len(sep) <= 16 {
			核对分割(t, strings.Repeat(sep+s, 1+128/(len(sep)+len(s)))+sep, sep)
		}
	})
}
