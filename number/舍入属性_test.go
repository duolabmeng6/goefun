package number_test

import (
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v3/number"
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
