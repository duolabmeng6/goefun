package array

import (
	"math/rand"
	"slices"
	"strconv"
	"testing"
)

// Benchmark平台排名 在各层数切换点分批取走全部元素，计入工作区重建。用纯二分树核对每个原下标。
func Benchmark平台排名(b *testing.B) {
	for _, n := range []int{4096, 4097, 8192, 8193, 16384, 32768, 32769, 65536, 100003, 131072, 131073, 262144} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rng := rand.New(rand.NewSource(162))
			ranks := make([]int, n)
			for i := range ranks {
				ranks[i] = rng.Intn(n - i)
			}
			removed := make([]uint64, (n+63)/64)
			var ref rankTree
			ref.reset(len(removed), 0, false)
			want := make([]int, n)
			ref.take(removed, slices.Clone(ranks), want)
			got := make([]int, n)
			var batch [64]int
			var index rankIndex
			for b.Loop() {
				index.build(len(removed), n)
				clear(removed)
				for i := 0; i < n; i += len(batch) {
					k := copy(batch[:], ranks[i:])
					index.take(removed, batch[:k], got[i:i+k])
				}
			}
			if !slices.Equal(got, want) {
				b.Fatal("平台排名结果不符")
			}
		})
	}
}
