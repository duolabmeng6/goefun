package text_test

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/utf8scan"
	"github.com/duolabmeng6/goefun/v2/text"
)

// 核对重复段 检查每次重用都有完整的字节证据。公开操作对照逐码点解码，包含跨段完成的最后一个码点。
func 核对重复段(t *testing.T, s string) {
	t.Helper()
	p, end := utf8scan.RepeatPrefix(s)
	if p != 0 {
		if p < 1 || end < 2*p || end > len(s) || end%p != 0 || strings.Repeat(s[:p], end/p) != s[:end] ||
			!utf8.RuneStart(s[0]) || end < len(s) && !utf8.RuneStart(s[end]) {
			t.Fatalf("不合法的重复段，段长 %d，结束位置 %d，输入长度 %d", p, end, len(s))
		}
	} else if end != 0 {
		t.Fatalf("段长为零，前缀长度为 %d", end)
	}
	chars := []rune(s)
	fixed := string(chars)
	n, bad := utf8scan.CountAndErrors(s)
	if n != len(chars) || bad != (len(fixed)-len(s))/2 || text.E取文本字数(s) != len(chars) {
		t.Fatalf("%d 字节，周期 %d，结束位置 %d，计数为 %d/%d", len(s), p, end, n, bad)
	}
	if text.E取文本左边(s, int64(len(s))) != fixed {
		t.Fatalf("%d 字节，分段修复错误", len(s))
	}
	if len(chars) > 0 && chars[0] >= 'a' && chars[0] <= 'z' {
		chars[0] -= 'a' - 'A'
	}
	if text.E文本首字母改大写(s) != string(chars) {
		t.Fatalf("%d 字节，首字母转换错误", len(s))
	}
	if len(chars) > 0 {
		chars[0], _ = utf8.DecodeRuneInString(s)
	}
	slices.Reverse(chars)
	if text.E文本颠倒(s) != string(chars) {
		t.Fatalf("%d 字节，周期 %d，结束位置 %d，颠倒结果不符", len(s), p, end)
	}
}

// Test重复段边界 覆盖最后一段与尾部的续字节能合并或不能合并的情形，以及首字节落在残缺编码内的输入。
func Test重复段边界(t *testing.T) {
	for _, unit := range []string{"a", "\xff", "a\x80甲", "e\u0301\ufffd", "单\xc2", "x\xe2\x82", "末\xf0", "猫\xf0\x9f\x92", "\x80\xc2", "\x82\xac\xe2", "\x80\x80\x80\xf1", "\xe0\x9f", "\xf4\x90", "甲" + strings.Repeat("b", 2013), "首" + strings.Repeat("q", 2014)} {
		prefix := strings.Repeat(unit, 16384/len(unit)+1)
		for _, tail := range []string{"", "末", "\x80", "\xac", "\x90\x80\x80", "\xa9\x80", "\xe2\x82"} {
			核对重复段(t, prefix+tail)
		}
	}
}

// Test重复段局部改变 检查候选误命中、段内替换一个字节以及恰好落在检测下限两侧的文本。
func Test重复段局部改变(t *testing.T) {
	r := rand.New(rand.NewSource(832))
	for _, size := range []int{8191, 8192, 8193, 16384, 20489, 65537} {
		for _, unit := range []string{"京12🌱", "\xf0\x80\x80\x80", "a\xff03", "x" + strings.Repeat("a", 31) + "xB"} {
			data := []byte(strings.Repeat(unit, size/len(unit)+1)[:size])
			核对重复段(t, string(data))
			for _, pos := range []int{0, 32, 8190, size - 1, r.Intn(size)} {
				data[pos] ^= 0xff
				核对重复段(t, string(data))
				data[pos] ^= 0xff
			}
		}
	}
}

// Fuzz重复段 对任意短周期和尾部核对完整解码结果。
func Fuzz重复段(f *testing.F) {
	f.Add("京\xe2\x82", "\xac")
	f.Add("\x80\xc2", "\x80")
	f.Add("订单\xff💡", "\xf0\x90")
	f.Add("a\xf1", "\x80\x80\x80")
	f.Fuzz(func(t *testing.T, unit, tail string) {
		if len(unit) == 0 || len(unit) > 2048 || len(tail) > 256 {
			return
		}
		核对重复段(t, strings.Repeat(unit, 8192/len(unit)+2)+tail)
	})
}
