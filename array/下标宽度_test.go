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
		a := permutedSample(input, make([]uint8, len(input)), k)
		prng.Seed(seed)
		b := permutedSample(input, make([]uint32, len(input)), k)
		prng.Seed(seed)
		c := permutedSample(input, make([]int, len(input)), k)
		if !slices.Equal(want[:k], a) || !slices.Equal(a, b) || !slices.Equal(b, c) {
			t.Fatalf("读取 %d 个元素时下标顺序不一致", k)
		}
	}
}
