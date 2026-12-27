package array

import (
	"math/bits"
	"math/rand"
	"strconv"
	"testing"
)

// Benchmark树状数组排名 使用相同的排名分批移除，单独测量包含二分和四分两种节点的纯 Go 索引。
func Benchmark树状数组排名(b *testing.B) {
	for _, n := range []int{257, 4096, 6001, 32768, 65537, 100003, 131072} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rng := rand.New(rand.NewSource(162))
			values := make([]int, n)
			for i := range values {
				values[i] = rng.Intn(n - i)
			}
			removed := make([]uint64, (n+63)/64)
			var tree rankTree
			var batch, positions [64]int
			for b.Loop() {
				tree.build(len(removed), n)
				clear(removed)
				for i := 0; i < n; i += len(batch) {
					k := copy(batch[:], values[i:])
					tree.take(removed, batch[:k], positions[:k])
				}
			}
			for i, mask := range removed {
				if got := bits.OnesCount64(mask); got != min(n-i*64, 64) {
					b.Fatalf("块 %d 已移除 %d 项", i, got)
				}
			}
		})
	}
}
