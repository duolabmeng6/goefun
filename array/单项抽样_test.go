package array_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Benchmark随机移除一项 每次先还原内容再移除，覆盖单元素以及启用和关闭锁的数组。
func Benchmark随机移除一项(b *testing.B) {
	defer random.E置随机数种子(0)
	for _, safe := range []bool{true, false} {
		for _, n := range []int{1, 8, 32, 256, 4096} {
			src := make([]string, n)
			for i := range src {
				src[i] = strconv.Itoa(i)
			}
			b.Run(strconv.FormatBool(safe)+"/"+strconv.Itoa(n), func(b *testing.B) {
				a := array.NewStrArrayFromCopy(src, safe)
				random.E置随机数种子(725)
				b.ReportAllocs()
				var item string
				for b.Loop() {
					a.Array = a.Array[:n]
					copy(a.Array, src)
					item = a.PopRand()
				}
				i, err := strconv.Atoi(item)
				if err != nil || i < 0 || i >= n || len(a.Array) != n-1 {
					b.Fatal("移除结果或数量不符")
				}
				for j, s := range a.Array {
					at := j
					if j >= i {
						at++
					}
					if s != src[at] {
						b.Fatal("剩余成员不符")
					}
				}
			})
		}
	}
}

// Test单项随机移除 用逐次取下标对照连续移除，检查共享切片的起点、尾值和随机序列。
func Test单项随机移除(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, safe := range []bool{false, true} {
		for _, n := range []int{0, 1, 2, 7, 32, 65, 129, 1025} {
			for _, seed := range []int64{1, -7, 1433} {
				storage := make([]string, n+2)
				for i := range storage {
					if i%9 != 0 {
						storage[i] = strconv.Itoa(i % 37)
					}
				}
				input := storage[1 : n+1]
				want := slices.Clone(storage)
				positions := make([]int, n)
				random.E置随机数种子(seed)
				for i := range positions {
					positions[i] = random.E取随机数(0, n-i-1)
				}
				next := random.E取随机数(0, 1<<30)
				random.E置随机数种子(seed)
				a := array.NewStrArrayFrom(input, safe)
				for i, pos := range positions {
					rest := want[1 : n-i+1]
					value := rest[pos]
					copy(rest[pos:], rest[pos+1:])
					if got := a.PopRand(); got != value || len(a.Array) != len(rest)-1 || cap(a.Array) != cap(input) ||
						&a.Array[:cap(a.Array)][0] != &storage[1] || !slices.Equal(storage, want) {
						t.Fatalf("锁 %t，长度 %d，种子 %d，第 %d 次移除得到 %q，期望 %q 或共享内容不符", safe, n, seed, i+1, got, value)
					}
				}
				if a.PopRand() != "" || len(a.Array) != 0 || !slices.Equal(storage, want) || random.E取随机数(0, 1<<30) != next {
					t.Fatalf("锁 %t，长度 %d，种子 %d，空数组或后续随机数不符", safe, n, seed)
				}
			}
		}
	}
}
