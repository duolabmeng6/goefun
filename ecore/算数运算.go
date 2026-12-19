package ecore

import (
	"math"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/Knetic/govaluate"
)

// E四舍五入 将数值按指定小数位缩放，加 0.5 后向零截断再还原。
//
// 位数小于 1 时按整数处理。负值不会按绝对值对称舍入，缩放结果须在 int 范围内。
func E四舍五入(欲被四舍五入的数值 float64, 被舍入的位置 int) float64 {
	var pow float64 = 1
	for i := 0; i < 被舍入的位置; i++ {
		pow *= 10
	}
	return float64(int((欲被四舍五入的数值*pow)+0.5)) / pow
}

// E取绝对值 返回浮点数的绝对值。
func E取绝对值(双精度小数型 float64) float64 {
	return math.Abs(双精度小数型)
}

// E取整 用 GoFrame 将输入转换为 int。浮点输入舍去小数部分，超出范围的值应预先检查。
func E取整(value interface{}) int {
	return gconv.Int(value)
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

// E置随机数种子 调用 [math/rand.Seed] 设置全局伪随机种子，传 0 时取当前纳秒时间戳。
//
// 是否生效取决于 Go 版本和运行配置。此调用不能保证 [E取随机数] 的序列可复现。
func E置随机数种子(欲置入的种子数值 int64) {
	if 欲置入的种子数值 == 0 {
		欲置入的种子数值 = time.Now().UnixNano()
	}
	rand.Seed(欲置入的种子数值)
}

// E取随机数 返回给定闭区间内的随机整数。最小值大于或等于最大值时直接返回最小值。
func E取随机数(欲取随机数的最小值 int, 欲取随机数的最大值 int) int {
	return grand.N(欲取随机数的最小值, 欲取随机数的最大值)
}

//更多的表达式用法请看这个
//https://github.com/Knetic/govaluate

//expression, err := govaluate.NewEvaluableExpression("(requests_made * requests_succeeded / 100) >= 90");
//
//parameters := make(map[string]interface{}, 8)
//parameters["requests_made"] = 100;
//parameters["requests_succeeded"] = 80;
//
//result, err := expression.Evaluate(parameters);

// E计算数学表达式 解析并求值表达式，返回结果文本。解析或求值失败时返回空串。
func E计算数学表达式(v string) string {
	expression, err := govaluate.NewEvaluableExpression(v)
	if err != nil {
		return ""
	}
	result, err := expression.Eval(nil)
	if err != nil {
		return ""
	}
	// result is now set to "50.0", the float64 value.
	return E到文本(result)
}
