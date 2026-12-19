package core_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v3/core"
)

var 抽样结果 []string

// Benchmark数组抽样 分别测量读取和移除。每个子测试先生成相同的随机数序列，移除操作计入还原输入的复制成本。
func Benchmark数组抽样(b *testing.B) {
	for _, n := range []int{32, 256, 4096, 65536, 131072} {
		src := make([]string, n)
		for i := range src {
			src[i] = strconv.Itoa(i)
		}
		for _, k := range []int{1, 8, n / 2, n} {
			name := fmt.Sprintf("%d取%d", n, k)
			b.Run("读取/"+name, func(b *testing.B) {
				a := core.NewStrArrayFrom(src, true)
				core.E置随机数种子(17)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					抽样结果 = a.Rands(k)
				}
			})
			b.Run("移除/"+name, func(b *testing.B) {
				a := core.NewStrArrayFromCopy(src, true)
				core.E置随机数种子(17)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					a.Array = a.Array[:n]
					copy(a.Array, src)
					抽样结果 = a.PopRands(k)
				}
			})
		}
	}
}
