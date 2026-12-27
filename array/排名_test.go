package array

import (
	"math/bits"
	"math/rand"
	"slices"
	"testing"
)

// Test块内排名属性 按照逐个清除最低位的模型核对每一个有效排名，覆盖跨字节进位与最高位。
func Test块内排名属性(t *testing.T) {
	check := func(mask uint64) {
		v := mask
		for rank := 0; v != 0; rank++ {
			if got, want := selectBit(mask, rank), bits.TrailingZeros64(v); got != want {
				t.Fatalf("掩码 %016x 排名 %d 获得 %d，期望 %d", mask, rank, got, want)
			}
			v &= v - 1
		}
	}
	for mask := uint64(1); mask <= 65535; mask++ {
		for shift := 0; shift < 64; shift += 16 {
			check(mask << shift)
		}
	}
	check(^uint64(0))
	rng := rand.New(rand.NewSource(1234))
	for i := 0; i < 8192; i++ {
		check(rng.Uint64())
	}
}

// Test移除排名属性 同一批次分别用平台索引和纯 Go 树状数组，逐批核对下标、掩码和重复移除。
// 连续选择首项和末项使若干子区间完全变空，可以检查相等的起点与不足整块的边界。
func Test移除排名属性(t *testing.T) {
	rng := rand.New(rand.NewSource(2530))
	for _, n := range []int{65, 127, 128, 129, 511, 512, 513, 4095, 4096, 4097, 32767, 32768, 32769, 131072, 262145} {
		for mode := 0; mode < 3; mode++ {
			var actual rankIndex
			var reference binaryIndex
			blocks := (n + 63) / 64
			actual.build(blocks)
			reference.build(blocks)
			removed := make([]uint64, blocks)
			model := make([]uint64, blocks)
			seen := make([]bool, n)
			var ranks, other, got, want [64]int
			for i := 0; i < n; {
				size := min(n-i, 1+rng.Intn(len(ranks)))
				for j := range ranks[:size] {
					switch mode {
					case 0:
						ranks[j] = 0
					case 1:
						ranks[j] = n - i - j - 1
					case 2:
						ranks[j] = rng.Intn(n - i - j)
					}
				}
				other = ranks
				actual.take(removed, ranks[:size], got[:size])
				reference.take(model, other[:size], want[:size])
				if !slices.Equal(got[:size], want[:size]) || !slices.Equal(removed, model) {
					t.Fatalf("总数 %d 模式 %d 第 %d 项起，平台与纯 Go 结果不同", n, mode, i)
				}
				for j, pos := range got[:size] {
					if pos < 0 || pos >= n || seen[pos] || (mode == 0 && pos != i+j) || (mode == 1 && pos != n-i-j-1) {
						t.Fatalf("总数 %d 模式 %d 第 %d 项下标 %d", n, mode, i+j, pos)
					}
					seen[pos] = true
				}
				i += size
			}
		}
	}
}
