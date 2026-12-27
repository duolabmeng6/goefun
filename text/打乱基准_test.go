package text_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/random"
	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark随机打乱 分别测量短文本、长文本和损坏序列，计时后检查每个码点的出现次数。
func Benchmark随机打乱(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, tc := range []struct {
		name, unit string
		repeat     int
	}{
		{"两字节", "ab", 1}, {"中文两字", "调序", 1}, {"短英文", "order-3019", 1}, {"短混排", "订单-23🌱", 1},
		{"长英文", "p9Rq2abC", 512}, {"长中文", "西湖杨柳", 1024}, {"长混排", "你好a🌏", 1024}, {"损坏", "a\xff京\xe2\x82", 1024},
	} {
		s := strings.Repeat(tc.unit, tc.repeat)
		b.Run(tc.name, func(b *testing.B) {
			random.E置随机数种子(899)
			var result string
			for b.Loop() {
				result = text.E文本随机文本(s)
			}
			a, c := []rune(s), []rune(result)
			slices.Sort(a)
			slices.Sort(c)
			if !slices.Equal(a, c) {
				b.Fatal("码点改变")
			}
		})
	}
}
