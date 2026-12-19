package random_test

import (
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v3/random"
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
