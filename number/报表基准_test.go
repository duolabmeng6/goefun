package number_test

import (
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/number"
)

// Benchmark报表舍入 每次处理一列 1024 行的单价、折扣或积分。两版在相同输入上计时，纠错结果由属性测试核对。
func Benchmark报表舍入(b *testing.B) {
	for _, row := range []struct {
		name   string
		digits int
		unit   float64
	}{
		{"取整", 0, 1.125}, {"到角", 1, 1.125}, {"到分", 2, 1.125}, {"四位", 4, 1.15625},
		{"积分列", 2, 1 << 44}, {"精细单价", 18, 0.125}, {"很小的数", 303, 1e-300}, {"超限", 309, 1.125},
	} {
		var input, output [1024]float64
		for i := range input {
			input[i] = float64(i-512) * row.unit
		}

		b.Run(row.name, func(b *testing.B) {
			for b.Loop() {
				for i, x := range input {
					output[i] = number.E四舍五入(x, row.digits)
				}
			}
			for i, x := range input {
				want := x
				if row.digits <= 4 || row.digits == 303 {
					scale := math.Pow10(row.digits)
					want = math.Round(x*scale) / scale
				}
				if output[i] != want {
					b.Fatal(i, output[i], want)
				}
			}
		})
	}
}
