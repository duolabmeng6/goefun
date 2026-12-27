package array_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Benchmark稀疏抽样 同时覆盖位图、稀疏表和密集表的临界大小。
func Benchmark稀疏抽样(b *testing.B) {
	defer random.E置随机数种子(0)
	input := make([]string, 1<<19)
	for i := range input {
		input[i] = strconv.Itoa(i)
	}
	for _, tc := range []struct {
		n      int
		counts []int
	}{
		{131072, []int{32, 64, 65, 96, 128, 192, 255, 256, 257, 512, 1024, 2048}},
		{262144, []int{128, 256, 512, 513, 1024, 2048, 4096}},
		{524288, []int{65, 128, 256, 512, 513, 1024, 2048, 4096, 8192, 16384}},
	} {
		a := array.NewStrArrayFrom(input[:tc.n], true)
		for _, k := range tc.counts {
			b.Run(fmt.Sprintf("%d取%d", tc.n, k), func(b *testing.B) {
				random.E置随机数种子(2764)
				b.ReportAllocs()
				var out []string
				for b.Loop() {
					out = a.Rands(k)
				}
				if len(out) != k || cap(out) != k {
					b.Fatal("样本长度或容量错误")
				}
				seen := make([]bool, tc.n)
				for _, value := range out {
					i, err := strconv.Atoi(value)
					if err != nil || i < 0 || i >= tc.n || seen[i] || input[i] != value {
						b.Fatalf("样本 %q 重复或内容错误", value)
					}
					seen[i] = true
				}
			})
		}
	}
}
