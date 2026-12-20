package expression_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/expression"
)

// 使用括号指定运算顺序。
func ExampleE计算数学表达式() {
	fmt.Println(expression.E计算数学表达式("(2 + 3) * 4"))
	// Output:
	// 20
}

// TestE计算数学表达式 核对运算优先级和非法表达式。
func TestE计算数学表达式(t *testing.T) {
	if got := expression.E计算数学表达式("1+2*3"); got != "7" {
		t.Errorf("得到 %v，期望 %v", got, "7")
	}
	if got := expression.E计算数学表达式("("); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}
