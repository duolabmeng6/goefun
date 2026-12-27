package text_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Test空白文本边界 核对非正次数、跨整块长度和重复文本的其他单字节与多字节输入。
func Test空白文本边界(t *testing.T) {
	for _, n := range []int{math.MinInt, -17, 0, 1, 15, 16, 17, 127, 128, 129, 1023, 1024, 1025, 4095, 4096, 4097, 8192, 8193, 1<<16 + 7} {
		want := strings.Repeat(" ", max(n, 0))
		if got := text.E取空白文本(n); got != want {
			t.Fatalf("重复 %d 次得到 %d 字节，期望 %d 个空格", n, len(got), len(want))
		}
		for _, s := range []string{"", " ", "  ", "\t", "\xff", "甲 🌳"} {
			if got, want := text.E取重复文本(n, s), strings.Repeat(s, max(n, 0)); got != want {
				t.Fatalf("重复 %q %d 次得到 %d 字节，期望 %d 字节且内容相同", s, n, len(got), len(want))
			}
		}
	}
}

// Benchmark生成空白文本 测量从常用缩进到多页填充的生成成本，调用时才确定长度。
func Benchmark生成空白文本(b *testing.B) {
	for _, n := range []int{1, 8, 127, 129, 512, 1024, 2031, 4096, 5344, 8192, 16385, 131072} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E取空白文本(n)
			}
			if got != strings.Repeat(" ", n) {
				b.Fatal("空白文本错误")
			}
		})
	}
}

// Benchmark重复文本 核对经过通用入口的空格与其他内容，覆盖短文本和分块边界。
func Benchmark重复文本(b *testing.B) {
	for _, tc := range []struct {
		name, s string
		n       int
	}{
		{"空格", " ", 2048},
		{"越过整块", " ", 4097},
		{"短横线", "-", 8},
		{"单次", "原文", 1},
		{"编号", "ID123", 32},
		{"单字", "李", 2048},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E取重复文本(tc.n, tc.s)
			}
			if got != strings.Repeat(tc.s, tc.n) {
				b.Fatal("重复文本错误")
			}
		})
	}
}
