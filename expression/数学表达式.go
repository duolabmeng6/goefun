package expression

import (
	"github.com/Knetic/govaluate"

	"github.com/duolabmeng6/goefun/v2/convert"
)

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
	return convert.E到文本(result)
}
