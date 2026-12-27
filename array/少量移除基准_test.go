package array_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Benchmark少量移除 每次移除至多一批成员，计入恢复输入的复制。用最后一次抽出的下标核对其余成员。
func Benchmark少量移除(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, n := range []int{4, 8, 16, 32, 56, 64, 65, 96, 128, 256, 512, 1023, 1024, 4096} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		for _, k := range []int{2, 3, 4, 8, 16, 32, 48, 64} {
			if k > n {
				break
			}
			b.Run(fmt.Sprintf("%d取%d", n, k), func(b *testing.B) {
				random.E置随机数种子(3813)
				a := array.NewStrArrayFromCopy(input, true)
				b.ReportAllocs()
				var out []string
				for b.Loop() {
					a.Array = a.Array[:n]
					copy(a.Array, input)
					out = a.PopRands(k)
				}
				if len(out) != k {
					b.Fatal("抽样数量不符")
				}
				seen := make([]bool, n)
				for _, s := range out {
					i, err := strconv.Atoi(s)
					if err != nil || i < 0 || i >= n || seen[i] {
						b.Fatal("样本重复或越界")
					}
					seen[i] = true
				}
				want := make([]string, 0, n-k)
				for i, x := range input {
					if !seen[i] {
						want = append(want, x)
					}
				}
				if !slices.Equal(want, a.Array) {
					b.Fatal("剩余成员顺序不符")
				}
			})
		}
	}
}
