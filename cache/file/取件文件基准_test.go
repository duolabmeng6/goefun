package file_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cache/file"
)

// Benchmark更新取件记录 让同一订单反复换状态，另测不同订单的轮流写入和文件重新创建。
func Benchmark更新取件记录(b *testing.B) {
	for _, tc := range []struct {
		name     string
		keyCount int
		a, next  any
	}{
		{"轮换编号", 1, int64(9007199254740993), int64(9007199254740994)},
		{"收货状态", 1, "待取", "已取"},
		{"备注增减", 1, "有赠品，请在三号台领取", "退款"},
		{"长单增减", 1, strings.Repeat("收据", 2800), "待取"},
		{"十六张单", 16, "待取", "已取"},
		{"写后删除", 0, "待取", "已取"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := file.NewFile缓存器(b.TempDir())
			keys := make([]string, max(tc.keyCount, 1))
			for i := range keys {
				keys[i] = "订单-" + strconv.Itoa(i+10001)
				if tc.keyCount > 0 {
					if err := c.Set(keys[i], tc.a, 3600); err != nil {
						b.Fatal(err)
					}
				}
			}
			a, v := tc.a, tc.next
			i := 0
			for b.Loop() {
				if err := c.Set(keys[i], v, 3600); err != nil {
					b.Fatal(err)
				}
				if tc.keyCount == 0 {
					if err := c.Del(keys[i]); err != nil {
						b.Fatal(err)
					}
				}
				i++
				if i == len(keys) {
					i = 0
					a, v = v, a
				}
			}
			got, err := c.Get(keys[0])
			if tc.keyCount == 0 {
				if !c.IsMiss(err) {
					b.Fatal("删除失败", got, err)
				}
				return
			}
			if i == 0 {
				v = a
			}
			if n, ok := v.(int64); ok {
				v = float64(n)
			}
			if err != nil || got != v {
				b.Fatal("状态不符", got, v, err)
			}
		})
	}
}
