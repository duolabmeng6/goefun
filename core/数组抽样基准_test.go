package core_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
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
				b.StopTimer()
				校验抽样(b, n, k, a.Array, false)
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
				b.StopTimer()
				校验抽样(b, n, k, a.Array, true)
			})
		}
	}
}

// 校验抽样 在计时结束后核对最后一批的数量、唯一性和未抽中成员的相对顺序。
func 校验抽样(b *testing.B, n, k int, rest []string, remove bool) {
	b.Helper()
	want := n
	if remove {
		want -= k
	}
	if len(抽样结果) != k || len(rest) != want {
		b.Fatal("抽样或剩余数量不符")
	}
	picked := make([]bool, n)
	for _, v := range 抽样结果 {
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 || i >= n || picked[i] || strconv.Itoa(i) != v {
			b.Fatalf("抽到重复或无效成员 %q", v)
		}
		picked[i] = true
	}
	for i, used := range picked {
		if !remove || !used {
			if rest[0] != strconv.Itoa(i) {
				b.Fatalf("剩余成员 %q 应为 %d", rest[0], i)
			}
			rest = rest[1:]
		}
	}
}
