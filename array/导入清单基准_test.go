package array_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/convert"
)

// Benchmark导入清单 比较几种调用方常用的输入，并检查转换和复制。
func Benchmark导入清单(b *testing.B) {
	type codes []string
	for _, n := range []int{1, 16, 4096} {
		ids := make([]string, n)
		count := make([]int, n)
		wide := make([]int64, n)
		prices := make([]float64, n)
		fields := make([]any, n)
		cells := make([][]byte, n)
		orders := make([]int64, n)
		measured := make([]float64, n)
		notes := make([][]byte, n)
		for i := range n {
			ids[i] = fmt.Sprintf("%06d", i+386)
			count[i], wide[i], prices[i] = i+386, int64(i+386), float64(i+386)/100
			cells[i] = []byte(ids[i])
			orders[i] = int64(2138416562611531776) + int64(i)
			measured[i] = []float64{math.SmallestNonzeroFloat64, -0.01, math.MaxFloat64, math.Copysign(0, -1)}[i%4]
			notes[i] = [][]byte{nil, {'X'}, []byte("退货"), []byte(ids[i])}[i%4]
			fields[i] = []any{ids[i], count[i], prices[i], false, nil, cells[i], uint64(i + 81), int32(i - 3)}[i%8]
		}
		raw, err := json.Marshal(ids)
		if err != nil {
			b.Fatal(err)
		}
		format := func(at func(int) any) []string {
			out := make([]string, n)
			for j := range n {
				out[j] = convert.E到文本(at(j))
			}
			return out
		}
		for _, tc := range []struct {
			name  string
			input any
			want  []string
		}{
			{"编号", ids, ids},
			{"混合", fields, format(func(j int) any { return fields[j] })},
			{"件数", count, format(func(j int) any { return count[j] })},
			{"大整数", wide, format(func(j int) any { return wide[j] })},
			{"单价", prices, format(func(j int) any { return prices[j] })},
			{"字节", cells, ids},
			{"具名", codes(ids), ids},
			{"JSON", raw, ids},
			{"长单号", orders, format(func(j int) any { return orders[j] })},
			{"极端数值", measured, format(func(j int) any { return measured[j] })},
			{"选填备注", notes, format(func(j int) any { return notes[j] })},
		} {
			b.Run(strconv.Itoa(n)+"/"+tc.name, func(b *testing.B) {
				var a array.StrArray
				for b.Loop() {
					if err := a.UnmarshalValue(tc.input); err != nil {
						b.Fatal(err)
					}
				}
				if !slices.Equal(a.Array, tc.want) {
					b.Fatal(n, tc.name)
				}
				a.Array[0] = "独立"
				if tc.want[0] == "独立" {
					b.Fatal("覆盖原切片")
				}
			})
		}
	}
}
