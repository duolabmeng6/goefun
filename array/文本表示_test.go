package array_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/array"
)

// 核对数组文本 对照标准库逐项加引号，结果与数组的安全模式无关。
func 核对数组文本(t *testing.T, data []string) {
	t.Helper()
	parts := make([]string, len(data))
	for i, s := range data {
		parts[i] = strconv.Quote(s)
	}
	want := "[" + strings.Join(parts, ",") + "]"
	for _, safe := range []bool{true, false} {
		copyData := slices.Clone(data)
		a := array.NewStrArrayFrom(copyData, safe)
		got := a.String()
		if got != want || !slices.Equal(a.Array, data) || !slices.Equal(copyData, data) {
			t.Fatalf("安全模式 %t，%d 项的结果或输入有误，长度 %d，期望 %d", safe, len(data), len(got), len(want))
		}
	}
}

// Test数组文本转义 覆盖所有单字节、合法替代字符、不可打印字符和超过短缓冲区的混合输入。
func Test数组文本转义(t *testing.T) {
	核对数组文本(t, nil)
	核对数组文本(t, []string{})
	data := []string{"", "\x00\x01\t\r\n", "\\\"'\x60", "订单\u00a0与\u3000", "组合e\u0301🌱\u200d", "\u2028\u2029\ufffd", "\xe2\x82", "\xc0\x80", "\xed\xa0\x80", "\xf0\x9f\x93", "\xf4\x90\x80\x80"}
	for i := 0; i < 256; i++ {
		data = append(data, string([]byte{byte(i)}))
	}
	for _, n := range []int{0, 1, 61, 63, 64, 126, 127, 128, 129, 255, 4095, 4096, 8192} {
		data = append(data, strings.Repeat("x", n)+"\x00", strings.Repeat("\xff", n), strings.Repeat("试", n))
	}
	核对数组文本(t, data)
	// 每项只送入一个码点，避免前面的转义掩盖后面需要转义的字符。
	block := make([]string, 4096)
	for base := 0; base <= utf8.MaxRune; base += len(block) {
		for i := range block {
			block[i] = string(rune(base + i))
		}
		核对数组文本(t, block)
	}
}

// Fuzz数组文本转义 由任意字节串构造空项、引号和控制字节并存的字符串列表。
func Fuzz数组文本转义(f *testing.F) {
	for _, s := range []string{"", "a\x00\x00b", "\xc1\x80\x00甲", "\n\t\\\"\x00\ufffd", "\u2028🌱\u200d\x7f"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 65536 {
			t.Skip()
		}
		核对数组文本(t, strings.SplitN(s, "\x00", 1024))
	})
}

// Test数组文本中间转义 把每个字节放在前导片段的各个位置，检查转义边界两侧不会丢字或重复。
func Test数组文本中间转义(t *testing.T) {
	for offset := range 24 {
		left := strings.Repeat("z", offset)
		right := strings.Repeat(".", 29-offset)
		data := make([]string, 0, 262)
		for i := range 256 {
			data = append(data, left+string([]byte{byte(i)})+right)
		}
		for _, v := range []string{"\t", "\ufffd", "\uffff", "\u200d", "🌱", "餐点", "\x80\xef\xbf\xbd", "\xe2\x82", "𠀀"} {
			data = append(data, left+v+right)
		}
		核对数组文本(t, data)
	}
}
