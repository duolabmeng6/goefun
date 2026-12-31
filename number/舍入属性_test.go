package number_test

import (
	"math"
	"math/big"
	"testing"

	"github.com/duolabmeng6/goefun/v2/number"
)

// Test舍入中点属性 使用可精确表示的二进制分数构造十进制中点，期望值由整数除法给出。
func Test舍入中点属性(t *testing.T) {
	for digits, pow5, pow10 := 0, 1, 1; digits <= 7; digits, pow5, pow10 = digits+1, pow5*5, pow10*10 {
		for odd := 1; odd < 2000; odd += 2 {
			x := math.Ldexp(float64(odd), -digits-1)
			want := float64((odd*pow5+1)/2) / float64(pow10)
			if pos, neg := number.E四舍五入(x, digits), number.E四舍五入(-x, digits); pos != want || neg != -want {
				t.Fatalf("%v 保留 %d 位，得到 %v 和 %v，绝对值应为 %v", x, digits, pos, neg, want)
			}
			if number.E四舍五入(want, digits) != want {
				t.Fatalf("中点舍入结果 %v 再舍入发生变化", want)
			}
		}
	}
	for _, x := range []float64{-0.5, 1.5, math.MaxFloat64, -math.MaxFloat64, math.Inf(1), math.Inf(-1)} {
		if number.E四舍五入(x, math.MaxInt) != x || number.E四舍五入(x, math.MinInt) != number.E四舍五入(x, 0) {
			t.Errorf("极值位数 %v", x)
		}
	}
}

// Test已足够精确的舍入 核对积分、原始单价和各档精度的边界。足够细的十进制刻度不应改变原有浮点值。
func Test已足够精确的舍入(t *testing.T) {
	check := func(x float64, d int) {
		t.Helper()
		got := number.E四舍五入(x, d)
		if math.Float64bits(got) != math.Float64bits(x) {
			t.Fatalf("%v 保留 %d 位得到 %v", x, d, got)
		}
	}
	for _, tc := range []struct {
		x float64
		d int
	}{
		{9007199254740990, 2}, {9007199254740991, 1}, {0.95, 22}, {118.09, 19}, {23.73, 20}, {4.75, 21}, {1.25, 24},
	} {
		check(tc.x, tc.d)
		check(-tc.x, tc.d)
	}
	// 10^d 介于 2^k 与 2^(k+1) 之间。超过 2^(52-k) 后，两侧的浮点间隔都大于 10^-d。
	scale := big.NewInt(1)
	for d := 1; d <= 308; d++ {
		scale.Mul(scale, big.NewInt(10))
		k := scale.BitLen() - 1
		bound := math.Ldexp(1, 52-k)
		if bound*math.Pow10(d) >= 1<<53 {
			t.Fatalf("精度 %d 的浮点缩放越过边界", d)
		}
		for _, x := range []float64{math.Nextafter(bound, math.Inf(1)), bound * 1.5, 2 * bound, math.MaxFloat64, 0} {
			check(x, d)
			check(-x, d)
		}
	}
}
