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
		a := array.NewStrArrayFromCopy(input, true)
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
				if cap(result) != k {
					b.Fatal("样本容量错误")
				}
				checkDraw(b, input, result, a.Array, k, false)
			})
		}
	}
}

// Benchmark移除工作区 覆盖分批门槛、工作区复用上限以及上限外的首个大小。
func Benchmark移除工作区(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, n := range []int{65, 128, 256, 1024, 4096, 8192, 16384, 32768, 32769} {
		input := make([]string, n)
		for i := range input {
			input[i] = strconv.Itoa(i)
		}
		count := max(65, n/2)
		b.Run(fmt.Sprintf("%d取%d", n, count), func(b *testing.B) {
			random.E置随机数种子(28011)
			a := array.NewStrArrayFromCopy(input, true)
			var out []string
			for b.Loop() {
				a.Array = a.Array[:n]
				copy(a.Array, input)
				out = a.PopRands(count)
			}
			checkDraw(b, input, out, a.Array, count, true)
		})
	}
}

// Benchmark连续抽取 在相同输入和种子下比较独立返回与复用切片，移除包含恢复输入的复制成本。
func Benchmark连续抽取(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, n := range []int{32, 4096, 65536, 131072} {
		src := make([]string, n)
		for i := range src {
			src[i] = strconv.Itoa(i)
		}
		for _, k := range []int{1, 8, n / 2, n} {
			for _, action := range []string{"读取", "移除"} {
				for _, mode := range []string{"独立", "复用"} {
					b.Run(fmt.Sprintf("%s/%s/%d取%d", mode, action, n, k), func(b *testing.B) {
						a := array.NewStrArrayFromCopy(src, true)
						dst := make([]string, k)
						draw, into := a.Rands, a.RandsInto
						remove := action == "移除"
						if remove {
							draw, into = a.PopRands, a.PopRandsInto
						}
						reuse := mode == "复用"
						random.E置随机数种子(17)
						var out []string
						for b.Loop() {
							if remove {
								a.Array = a.Array[:n]
								copy(a.Array, src)
							}
							if reuse {
								out = dst[:into(dst)]
							} else {
								out = draw(k)
							}
						}
						checkDraw(b, src, out, a.Array, k, remove)
					})
				}
			}
		}
	}
}

// checkDraw 核对数量、成员唯一性、原值及余下成员的顺序。仅在计时结束后执行。
func checkDraw(b *testing.B, src, out, rest []string, k int, remove bool) {
	b.Helper()
	n := len(src)
	if len(out) != k || remove && len(rest) != n-k || !remove && len(rest) != n {
		b.Fatal("抽取数量不符")
	}
	seen := make([]bool, n)
	for _, v := range out {
		i, err := strconv.Atoi(v)
		if err != nil || i < 0 || i >= n || seen[i] || src[i] != v {
			b.Fatalf("抽到重复或无效成员 %q", v)
		}
		seen[i] = true
	}
	for i, used := range seen {
		if !remove || !used {
			if rest[0] != src[i] {
				b.Fatal("剩余成员顺序改变")
			}
			rest = rest[1:]
		}
	}
}
