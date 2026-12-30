package array

import (
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
)

// Test抽样下标宽度 在可分配的小规模数据上同时执行三种下标实现，核对自交换和完整的最后一批。
func Test抽样下标宽度(t *testing.T) {
	defer prng.Seed(0)
	input := make([]string, 256)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	for _, k := range []int{0, 1, 63, 64, 65, 255, 256} {
		seed := int64(k + 1)
		want := slices.Clone(input)
		prng.Seed(seed)
		for i := 0; i < k; i++ {
			j := prng.Int(i, len(input)-1)
			want[i], want[j] = want[j], want[i]
		}
		prng.Seed(seed)
		a := permutedSample(input, make([]uint8, len(input)), k, nil)
		prng.Seed(seed)
		b := permutedSample(input, make([]uint32, len(input)), k, nil)
		prng.Seed(seed)
		c := permutedSample(input, make([]int, len(input)), k, nil)
		if !slices.Equal(want[:k], a) || !slices.Equal(a, b) || !slices.Equal(b, c) {
			t.Fatalf("读取 %d 个元素时下标顺序不一致", k)
		}
	}
}

// Test稀疏交换链 对照实际交换。用一个桶强制每条记录碰撞，新旧两种整数宽度都要得到相同顺序。
// 对未被桶头引用的位置预填非法下标，检查复用时只清空桶头是否足够。
func Test稀疏交换链(t *testing.T) {
	defer prng.Seed(0)
	for _, n := range []int{2, 7, 31, 64, 65, 129, 256, 8191} {
		src := make([]string, n)
		for i := range src {
			src[i] = strconv.Itoa(i)
		}
		for _, size := range []int{1, 2, min(n, 65), min(n, 192), min(n, 513)} {
			for _, seed := range []int64{1, 27, -611, 13971} {
				prng.Seed(seed)
				want := slices.Clone(src)
				for i := range size {
					j := prng.Int(i, n-1)
					want[i], want[j] = want[j], want[i]
				}
				next := prng.Int(0, 1<<30)
				for _, buckets := range []int{1, 2, 8, 64, 1024} {
					small := make([]uint32, buckets+2*size)
					wide := make([]int, len(small))
					for i := buckets; i < len(small); i++ {
						small[i] = ^uint32(0)
						wide[i] = -1
					}
					prng.Seed(seed)
					a := sampleWithIndex(src, small, size, buckets, nil)
					nextA := prng.Int(0, 1<<30)
					prng.Seed(seed)
					b := sampleWithIndex(src, wide, size, buckets, nil)
					if !slices.Equal(a, want[:size]) || !slices.Equal(b, a) || prng.Int(0, 1<<30) != next || nextA != next {
						t.Fatalf("长度 %d 抽 %d，种子 %d，桶数 %d，结果或后续随机数不符", n, size, seed, buckets)
					}
				}
			}
		}
	}
}
