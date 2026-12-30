package random_test

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/random"
)

// Test闭区间序列属性 用任意精度整数对照拒绝取样、跨零区间和整个 int 范围，检查随机序列消耗。
func Test闭区间序列属性(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, seed := range []int64{1, -1, 65537, math.MinInt64, math.MaxInt64} {
		random.E置随机数种子(seed)
		ref := rand.New(rand.NewSource(seed))
		for i := 0; i < 128; i++ {
			for _, bounds := range [][2]int{
				{math.MinInt, math.MaxInt}, {math.MinInt, 0}, {-1, math.MaxInt}, {math.MaxInt - 9, math.MaxInt},
				{math.MinInt, math.MinInt + 20}, {-15, 4}, {17, 17}, {3, 0}, {-56, -10}, {0, i},
			} {
				lo, hi := bounds[0], bounds[1]
				want := 参考闭区间(ref, lo, hi)
				if got := random.E取随机数(lo, hi); got != want {
					t.Fatalf("种子 %d 第 %d 轮区间 %v 得到 %d，期望 %d", seed, i, bounds, got, want)
				}
			}
		}
	}
}

// 参考闭区间 按数学区间宽度求余。全宽区间沿用直接把随机位解释为 int 的约定。
func 参考闭区间(src *rand.Rand, lo, hi int) int {
	if lo >= hi {
		return lo
	}
	if lo == math.MinInt && hi == math.MaxInt {
		return int(src.Uint64())
	}
	start := big.NewInt(int64(lo))
	width := new(big.Int).Sub(big.NewInt(int64(hi)), start)
	width.Add(width, big.NewInt(1))
	total := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	skip := new(big.Int).Mod(total, width)
	for {
		x := new(big.Int).SetUint64(uint64(uint(src.Uint64())))
		if x.Cmp(skip) >= 0 {
			x.Mod(x, width)
			return int(x.Add(x, start).Int64())
		}
	}
}

// Test随机地址序列属性 每次按顺序使用四个闭区间内的整数，下一次取数也须相同。
func Test随机地址序列属性(t *testing.T) {
	defer random.E置随机数种子(0)
	const seed = 20261220
	random.E置随机数种子(seed)
	r := rand.New(rand.NewSource(seed))
	part := func() int { return 参考闭区间(r, 50, 254) }
	for i := 0; i < 512; i++ {
		want := fmt.Sprintf("%d.%d.%d.%d", part(), part(), part(), part())
		if got := random.E取随机ip(); got != want {
			t.Fatalf("第 %d 个地址得到 %q，期望 %q", i, got, want)
		}
	}
	testcheck.Requiref(t, random.E取随机数(50, 254) == part(), "地址之后的随机序列发生变化")
}

// Test随机排名跨批序列 用任意精度余数模型核对多批排名。宽区间有较高的拒绝概率，单项不能推进序列。
func Test随机排名跨批序列(t *testing.T) {
	defer random.E置随机数种子(0)
	for _, seed := range []int64{19, -7, 21521, math.MinInt64, math.MaxInt64} {
		random.E置随机数种子(seed)
		ref := rand.New(rand.NewSource(seed))
		var ranks prng.Ranks
		for _, total := range []int{1, 2, 63, 64, 65, 127, 128, 129, 1025, math.MaxInt/2 + 1024, math.MaxInt/3 + 512, math.MaxInt} {
			count := min(total, 257)
			for i := 0; i < count; {
				batch := ranks.Batch(total-i, count-i)
				testcheck.Requiref(t, len(batch) == min(len(ranks), count-i) && cap(batch) == len(batch), "末批长度或容量不符")
				for _, value := range batch {
					if want := 参考闭区间(ref, 0, total-i-1); value != want {
						t.Fatalf("种子 %d，长度 %d，序号 %d，得到 %d，期望 %d", seed, total, i, value, want)
					}
					i++
				}
				clear(batch)
			}
			if got, want := random.E取随机数(math.MinInt, math.MaxInt), 参考闭区间(ref, math.MinInt, math.MaxInt); got != want {
				t.Fatalf("种子 %d，长度 %d 后的下一次取数不同", seed, total)
			}
		}
	}
}
