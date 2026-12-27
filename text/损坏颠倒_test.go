package text_test

import (
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// 核对损坏颠倒 对照标准库的码点切片，二次颠倒应等于逐个替换坏字节后的原文。
func 核对损坏颠倒(t *testing.T, s string) {
	t.Helper()
	r := []rune(s)
	slices.Reverse(r)
	got := text.E文本颠倒(s)
	if got != string(r) {
		t.Fatalf("输入 %d 字节，逆序结果有误，输出 %d 字节", len(s), len(got))
	}
	if text.E文本颠倒(got) != string([]rune(s)) {
		t.Fatalf("输入 %d 字节，二次颠倒结果有误", len(s))
	}
}

// Test损坏颠倒切口 覆盖三种缓冲区的切口、相邻片段组成的完整字符与逐个损坏的字节。
func Test损坏颠倒切口(t *testing.T) {
	for _, edge := range []int{64, 67, 256, 512, 2048, 4096} {
		for offset := -4; offset <= 4; offset++ {
			for _, seq := range []string{"京", "é", "\ufffd", "💡", "\xff", "\xf0\x90\x80", "\xff\x80\x80\x80", "\xed\xa0\x80"} {
				end := strings.Repeat("A", edge+offset)
				核对损坏颠倒(t, "前\xff"+seq+end)
				核对损坏颠倒(t, strings.Repeat("甲\xff", 543)+seq+end+"\xe2")
				核对损坏颠倒(t, strings.Repeat("\xff", edge+offset)+seq)
			}
		}
	}
}

// Test损坏颠倒密度 对照损坏密度分界两侧、预留空间接近用尽的输入和固定种子的随机数据。
func Test损坏颠倒密度(t *testing.T) {
	r := rand.New(rand.NewSource(634))
	for _, n := range []int{0, 1, 7, 8, 63, 64, 65, 67, 255, 256, 257, 2047, 2048, 2049, 4096, 16385} {
		for _, bad := range []int{0, n/32 - 1, n / 32, n/32 + 1, n - 1, n} {
			if bad < 0 || bad > n {
				continue
			}
			buf := []byte(strings.Repeat("a", n))
			for _, i := range r.Perm(n)[:bad] {
				buf[i] = 0xff
			}
			核对损坏颠倒(t, string(buf))
		}
		buf := make([]byte, n)
		for range 8 {
			r.Read(buf)
			核对损坏颠倒(t, string(buf))
		}
	}
}

// Fuzz损坏颠倒 检查任意字节序列的逐码点逆序和再次颠倒。
func Fuzz损坏颠倒(f *testing.F) {
	f.Add("甲\xe2\x82\xac\xff\x80\u0301💡")
	f.Add(strings.Repeat("x\xff\x80中", 694) + "\xe2")
	f.Add(strings.Repeat("\xf4", 2051))
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) <= 65536 {
			核对损坏颠倒(t, s)
		}
	})
}

// Test三字节逆序分组 检查连续三字节码点、插入不同宽度的字符以及多组写入跨越临时缓冲区的情形。
func Test三字节逆序分组(t *testing.T) {
	var all strings.Builder
	for r := rune(0x800); r <= 0xffff; r++ {
		if r < 0xd800 || r > 0xdfff {
			all.WriteRune(r)
		}
	}
	核对损坏颠倒(t, all.String())
	for _, count := range []int{4, 5, 8, 9, 42, 43, 85, 86, 168, 169, 170, 171} {
		chars := []rune(all.String()[:3*count])
		src := string(chars)
		for _, part := range []string{"a", "é", "\ufffd", "💡", "\r\n", "\x80", "\xe2\x82", ""} {
			for at := 0; at <= min(10, count); at++ {
				index := (count - at) * 3
				核对损坏颠倒(t, src[:index]+part+src[index:])
			}
		}
	}
}
