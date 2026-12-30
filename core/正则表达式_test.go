package core_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 查找所有带编号的条目。
func ExampleNew正则表达式() {
	r, ok := core.New正则表达式("编号([0-9]+)", "编号12 编号34")
	if !ok {
		panic("没有匹配项")
	}
	fmt.Println(r.E取匹配数量())
	// Output:
	// 2
}

// TestNew正则表达式 验证未命中时仍返回可用对象。
func TestNew正则表达式(t *testing.T) {
	r, ok := core.New正则表达式("[0-9]+", "abc")
	testcheck.Requiref(t, !ok && r != nil && r.E取匹配数量() == 0, "匹配状态 %v，结果 %v", ok, r)
}
