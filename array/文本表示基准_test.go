package array_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
)

// Benchmark数组文本 比较纯文本、需要转义以及包含非法 UTF-8 的字符串。结果按 strconv.Quote 核对。
func Benchmark数组文本(b *testing.B) {
	for _, tc := range []struct {
		name string
		n    int
		unit string
	}{
		{"空数组", 0, ""}, {"单项", 1, "你好"}, {"短英文", 8, "GoEfun"}, {"短中文", 8, "示例片段"},
		{"编号", 4096, "order-"}, {"中文", 4096, "新建订单"}, {"混排", 4096, "订单📦 №"},
		{"多处转义", 4096, "\x00a\r\n\"\\\t例"}, {"损坏字节", 4096, "\xff\x80例"},
		{"长行", 32, strings.Repeat("支出 211.23 元，日期 2026-12-27。", 1024)},
		{"长行末尾转义", 32, strings.Repeat("line", 1024) + "\n"},
	} {
		data := make([]string, tc.n)
		expect := make([]string, tc.n)
		for i := range data {
			data[i] = fmt.Sprintf("%s%d", tc.unit, i)
			expect[i] = strconv.Quote(data[i])
		}
		want := "[" + strings.Join(expect, ",") + "]"
		b.Run(tc.name, func(b *testing.B) {
			a := array.NewStrArrayFrom(data, true)
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = a.String()
			}
			if got != want {
				b.Fatalf("结果 %d 字节，期望 %d 字节", len(got), len(want))
			}
		})
	}
}
