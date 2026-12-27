package array_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Benchmark随机打乱 重复原地打乱给定数组，计时后核对全部元素。
func Benchmark随机打乱(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, n := range []int{2, 16, 63, 65, 4096, 131072} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			data := make([]string, n)
			for i := range data {
				data[i] = strconv.Itoa(i)
			}
			want := slices.Clone(data)
			a := array.NewStrArrayFrom(data)
			random.E置随机数种子(808)
			for b.Loop() {
				a.Shuffle()
			}
			slices.Sort(want)
			slices.Sort(data)
			if !slices.Equal(data, want) {
				b.Fatal("成员改变")
			}
		})
	}
}
