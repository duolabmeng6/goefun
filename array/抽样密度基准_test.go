package array_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Benchmark读取密度 对比不同长度与取样比例，包含小数组、稀疏抽取和整批读取。
func Benchmark读取密度(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, tc := range []struct {
		size   int
		counts []int
	}{
		{32, []int{4, 8, 10, 16, 32}},
		{128, []int{9, 32, 64, 128}},
		{4096, []int{10, 16, 32, 64, 128, 129}},
		{131072, []int{8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096, 4097, 32768, 65536, 131072}},
	} {
		input := make([]string, tc.size)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		a := array.NewStrArrayFrom(input, true)
		for _, k := range tc.counts {
			b.Run(fmt.Sprintf("%d取%d", tc.size, k), func(b *testing.B) {
				random.E置随机数种子(17)
				var result []string
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					result = a.Rands(k)
				}
				b.StopTimer()
				if len(result) != k || cap(result) != k {
					b.Fatal("样本长度或容量错误")
				}
				seen := make([]bool, len(input))
				for _, item := range result {
					i, err := strconv.Atoi(item)
					if err != nil || i < 0 || i >= len(input) || seen[i] || input[i] != item {
						b.Fatalf("重复或无效样本 %q", item)
					}
					seen[i] = true
				}
			})
		}
	}
}
