package text_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark替换记录 区分重复行、编号不同的订单、只在局部相同的连续片段和共同后缀。
func Benchmark替换记录(b *testing.B) {
	var orders, common, words strings.Builder
	for i := range 4096 {
		fmt.Fprintf(&orders, "门店 %d 已完成订单，取件码 %06d，凭码发货。\n", i%23, 74831+i)
		fmt.Fprintf(&common, "条码 %07d 和原始编码，号码 %06d\n", i, 50134+i)
		fmt.Fprintf(&words, "row #%07d: %s item (unit %d)\n", i, []string{"ACTIVE", "Active", "active"}[i%3], i%11)
	}
	line := "门店 1 已完成订单，取件码 074831，凭码发货。\n"
	for _, tc := range []struct {
		name, s, old, next string
		start, n           int
		sensitive          bool
	}{
		{"编号不同", orders.String(), "取件码", "订单号", 1, -1, false},
		{"订单限次", orders.String(), "取件码", "订单号", 137, 1905, true},
		{"同尾未命中", common.String(), "取件码", "订单号", 1, -1, false},
		{"重复行", strings.Repeat(line, 4096), "取件码", "订单号", 1, -1, false},
		{"重复后变化", strings.Repeat(line, 257) + orders.String(), "取件码", "订单号", 1, -1, true},
		{"编号后重复", orders.String() + strings.Repeat(line, 4096), "取件码", "订单号", 1, -1, false},
		{"折叠分散", words.String(), "active", "loaded", 1, -1, false},
		{"折叠重复", strings.Repeat("aCtIvE 会员!\n", 8192), "active", "loaded", 1, -1, false},
		{"相邻", strings.Repeat("abc", 65536), "abc", "￥", 1, -1, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			want := 替换参考(tc.s, tc.old, tc.next, tc.start, tc.n, tc.sensitive)
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E子文本替换(tc.s, tc.old, tc.next, tc.start, tc.n, tc.sensitive)
			}
			if got != want {
				b.Fatal("替换结果与逐个位置比较不符")
			}
		})
	}
}
