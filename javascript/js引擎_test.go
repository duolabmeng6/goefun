package javascript_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/javascript"
)

// 把两个整数传给 JavaScript 函数。
func ExampleRunJs() {
	fmt.Println(javascript.RunJs(`function add(a,b){return a+b}`, "add", 2, 3))
	// Output:
	// 5
}

// TestRunJs 验证中文参数传递及函数不存在时的错误。
func TestRunJs(t *testing.T) {
	testcheck.Equal(t, javascript.RunJs(`function echo(x){return x}`, "echo", "你好"), "你好")
	defer func() {
		testcheck.Checkf(t, recover() != nil, "函数缺失时应 panic")
	}()
	javascript.RunJs("", "missing")
}
