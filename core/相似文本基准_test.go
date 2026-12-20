package core_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark相似文本 逐次核对按字节匹配的长度和百分比，覆盖订单单处变动、短串、无公共字节及重复片段。
func Benchmark相似文本(b *testing.B) {
	var batch strings.Builder
	for i := 0; i < 96; i++ {
		fmt.Fprintf(&batch, "订单 %06d 上海门店 已配送 金额 %06d 元\n", 100+i, i*97)
	}
	records := batch.String()
	changed := strings.Replace(records, "000148", "0001X8", 1)
	repeat := strings.Repeat("ab", 1024)
	rng := rand.New(rand.NewSource(261219))
	draw := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Intn(128))
		}
		return string(b)
	}
	left, right := draw(1024), draw(1024)
	for _, tc := range []struct {
		name, a, b string
		want       int
	}{
		{"空串", "订单", "", 0},
		{"短句", "订单000148 已签收", "订单000148 已签名", 19},
		{"短句无交集", "abCDeF", "xyz123", 0},
		{"相同原文", records, strings.Clone(records), len(records)},
		{"末尾修改", records + "0", records + "1", len(records)},
		{"中间修改", records, changed, len(records) - 1},
		{"首行插入", records, "# 已核对\n" + records, len(records)},
		{"长串无交集", strings.Repeat("a", 4096), strings.Repeat("b", 4096), 0},
		{"交替错位", repeat, repeat[1:] + "a", len(repeat) - 1},
		{"重复长前缀", strings.Repeat("a", 1024) + strings.Repeat("b", 1024), strings.Repeat("a", 2048), 1024},
		{"分散修改", strings.Repeat("12345|x", 48), strings.Repeat("12345|y", 48), 48 * 6},
		{"任意字节", left, right, 10},
		{"首串较短", "k", records + "k", 1},
		{"次串较短", records + "k", "k", 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			want := float64(tc.want) * 200 / float64(len(tc.a)+len(tc.b))
			for i := 0; i < b.N; i++ {
				ratio := -1.0
				if n := core.E文本相似文本(tc.a, tc.b, &ratio); n != tc.want || ratio != want {
					b.Fatalf("第 %d 次得到 %d 字节、%v%%，期望 %d 字节、%v%%", i+1, n, ratio, tc.want, want)
				}
			}
		})
	}
}
