package array_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
)

// Benchmark整理订单 对照相同的订单号，先还原输入再执行一次编辑。分组在计时后拼接核对。
func Benchmark整理订单(b *testing.B) {
	for _, n := range []int{16, 4096} {
		src := make([]string, n)
		for i := range src {
			src[i] = strconv.Itoa((2017*i + 173) % n)
		}

		asc := slices.Sorted(slices.Values(src))
		desc, rev := slices.Clone(asc), slices.Clone(src)
		slices.Reverse(desc)
		slices.Reverse(rev)
		inserted := slices.Concat(src[:n/3], []string{"新"}, src[n/3:])
		fill := slices.Repeat([]string{"新"}, n)
		empty := make([]string, n)
		left, right := slices.Concat(fill, src), slices.Concat(src, fill)
		for _, tc := range []struct {
			name  string
			room  int
			want  []string
			apply func(*array.StrArray) *array.StrArray
		}{
			{"升序", 0, asc, func(a *array.StrArray) *array.StrArray { return a.Sort() }},
			{"降序", 0, desc, func(a *array.StrArray) *array.StrArray { return a.Sort(true) }},
			{"翻转", 0, rev, (*array.StrArray).Reverse},
			{"插入", 0, inserted, func(a *array.StrArray) *array.StrArray { return a.InsertBefore(n/3, "新") }},
			{"原地插入", 1, inserted, func(a *array.StrArray) *array.StrArray { return a.InsertBefore(n/3, "新") }},
			{"清空", 0, empty, func(a *array.StrArray) *array.StrArray { return a.Fill(0, n, "") }},
			{"预留补空", n, slices.Concat(src, empty), func(a *array.StrArray) *array.StrArray { return a.Pad(2*n, "") }},
			{"左补空", 0, slices.Concat(empty, src), func(a *array.StrArray) *array.StrArray { return a.Pad(-2*n, "") }},
			{"替换", 0, fill, func(a *array.StrArray) *array.StrArray { return a.Fill(0, n, "新") }},
			{"扩容", 0, right, func(a *array.StrArray) *array.StrArray { return a.Fill(n, n, "新") }},
			{"预留", n, right, func(a *array.StrArray) *array.StrArray { return a.Fill(n, n, "新") }},
			{"右补", 0, right, func(a *array.StrArray) *array.StrArray { return a.Pad(2*n, "新") }},
			{"预留右补", n, right, func(a *array.StrArray) *array.StrArray { return a.Pad(2*n, "新") }},
			{"左补", 0, left, func(a *array.StrArray) *array.StrArray { return a.Pad(-2*n, "新") }},
		} {
			b.Run(fmt.Sprintf("%d/%s", n, tc.name), func(b *testing.B) {
				buf := make([]string, n, n+tc.room)
				a := array.NewStrArrayFrom(buf, true)
				for b.Loop() {
					copy(buf, src)
					a.Array = buf
					tc.apply(a)
				}
				if !slices.Equal(a.Array, tc.want) {
					b.Fatal("编辑结果不符")
				}
			})
		}
		for _, safe := range []bool{false, true} {
			for _, width := range []int{1, 7, 32, 257} {
				b.Run(fmt.Sprintf("%d/分组%t/%d", n, safe, width), func(b *testing.B) {
					a := array.NewStrArrayFrom(src, safe)
					var parts [][]string
					for b.Loop() {
						parts = a.Chunk(width)
					}
					if len(parts) != (n+width-1)/width || !slices.Equal(slices.Concat(parts...), src) {
						b.Fatal("拼接结果不符")
					}
				})
			}
		}
	}
}
