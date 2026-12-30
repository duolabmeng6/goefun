package expression_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/expression"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 使用括号指定运算顺序。
func ExampleE计算数学表达式() {
	fmt.Println(expression.E计算数学表达式("(2 + 3) * 4"))
	// Output:
	// 20
}

// TestE计算数学表达式 核对运算优先级和非法表达式。
func TestE计算数学表达式(t *testing.T) {
	testcheck.Equal(t, expression.E计算数学表达式("1+2*3"), "7")
	testcheck.Equal(t, expression.E计算数学表达式("("), "")
}
