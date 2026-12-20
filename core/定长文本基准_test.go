package core_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark定长文本 测量定长覆盖、首字母大写和按码点逆序的耗时，计时后核对结果。
func Benchmark定长文本(b *testing.B) {
	for _, tc := range []struct {
		name, unit string
		count      int
	}{
		{"短信", "hello 北京🌱 订单 219", 1},
		{"英文", "quantity=1280, color=red\n", 8192},
		{"中文", "本月订单已结清，预计周二发货。\n", 4096},
		{"混排", "order-003 南京仓库 🏷️ €9\n", 4096},
		{"损坏", "hi\xff\xe2\x82 北京 \x8f\n", 4096},
	} {
		s := strings.Repeat(tc.unit, tc.count)
		chars := []rune(s)
		mid := len(chars) / 2
		for _, op := range []string{"覆盖两字", "覆盖半段", "替换串不足", "首字母", "颠倒"} {
			b.Run(tc.name+"/"+op, func(b *testing.B) {
				at, n, sub := mid, 2, "春🌱夏"
				want := append([]rune(nil), chars...)
				var run func() string
				switch op {
				case "颠倒":
					for i, r := range chars {
						want[len(chars)-1-i] = r
					}
					run = func() string { return core.E文本颠倒(s) }
				case "首字母":
					if want[0] >= 'a' && want[0] <= 'z' {
						want[0] -= 'a' - 'A'
					}
					run = func() string { return core.E文本首字母改大写(s) }
				default:
					if op == "替换串不足" {
						sub = "甲"
					}
					if op == "覆盖半段" {
						at, n, sub = mid/2, mid, strings.Repeat("春a", mid)
					}
					if r := []rune(sub); len(r) >= n {
						copy(want[at:], r[:n])
					}
					run = func() string { return core.E文本替换(s, at, n, sub) }
				}
				result := string(want)
				if op == "替换串不足" {
					result = s
				}
				var got string
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					got = run()
				}
				b.StopTimer()
				if got != result {
					b.Fatalf("得到 %d 字节，与期望的 %d 字节内容不同", len(got), len(result))
				}
			})
		}
	}
}
