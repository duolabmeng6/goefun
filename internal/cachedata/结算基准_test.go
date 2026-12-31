package cachedata

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

// Benchmark结算缓存 比较持久化后端共用的订单值编码与读取。计时不包含网络和写盘。
func Benchmark结算缓存(b *testing.B) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"整数单号", int64(9007199254740993)},
		{"文本单号", "字-000386"},
		{"状态", true},
		{"空值", nil},
		{"价格", 12.90},
		{"条目", map[string]any{"书名": "汉字 & Go <上>", "数量": 3, "状态": "待取"}},
	} {
		raw, endTime, err := Encode(tc.value, math.MaxInt64)
		want, err2 := json.Marshal(&Record{DataType: fmt.Sprintf("%T", tc.value), Item: Item{tc.value, math.MaxInt64}})
		if err != nil || err2 != nil || endTime != math.MaxInt64 || string(want) != string(raw) {
			b.Fatal(tc.name, string(raw), err)
		}
		b.Run("写/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				if out, end, e := Encode(tc.value, math.MaxInt64); e != nil || end != math.MaxInt64 || len(out) != len(want) {
					b.Fatal(e, end)
				}
			}
		})
		b.Run("读/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, e := Read(raw, true); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
