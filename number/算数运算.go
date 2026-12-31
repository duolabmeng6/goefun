package number

import (
	"math"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// E四舍五入 保留指定小数位数，中点向远离零的方向舍入。位数非正时取整。
// 正位数先按十进制缩放，再对 float64 结果取整。位数超过 308 或缩放后绝对值达到 2^53 时返回原值。
func E四舍五入(欲被四舍五入的数值 float64, 被舍入的位置 int) float64 {
	if 被舍入的位置 <= 0 {
		return math.Round(欲被四舍五入的数值)
	}
	scale := math.Pow10(被舍入的位置)
	// 缩放结果达到 2^53 后，相邻浮点数的间距已经超过所要求的十进制刻度。
	if value := 欲被四舍五入的数值 * scale; math.Abs(value) < 1<<53 {
		return math.Round(value) / scale
	}
	return 欲被四舍五入的数值
}

// E取绝对值 返回浮点数的绝对值。
func E取绝对值(双精度小数型 float64) float64 {
	return math.Abs(双精度小数型)
}

// E取整 将输入转换为 int。浮点输入舍去小数部分，超出范围的值应预先检查。
func E取整(value interface{}) int {
	return int(convert.E到整数(value))
}

// E求次方 返回第一个参数的指定次幂，特殊值遵循 [math.Pow] 的规则。
func E求次方(欲求次方数值 float64, 次方数 float64) float64 {
	return math.Pow(欲求次方数值, 次方数)
}

// E求平方根 返回非负数的平方根。负数返回 NaN。
func E求平方根(欲求平方根的数值 float64) float64 {
	return math.Sqrt(欲求平方根的数值)
}

// E求正弦 返回指定弧度角的正弦值。
func E求正弦(欲进行计算的角 float64) float64 {
	return math.Sin(欲进行计算的角)
}

// E求余弦 返回指定弧度角的余弦值。
func E求余弦(欲进行计算的角 float64) float64 {
	return math.Cos(欲进行计算的角)
}

// E求正切 返回指定弧度角的正切值。
func E求正切(欲进行计算的角 float64) float64 {
	return math.Tan(欲进行计算的角)
}

// E求反正切 返回输入的反正切值，单位为弧度。
func E求反正切(欲求其反正切值的数值 float64) float64 {
	return math.Atan(欲求其反正切值的数值)
}
