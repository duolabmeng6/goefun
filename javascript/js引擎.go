// Package javascript 提供在独立 Otto 环境中调用 JavaScript 函数的入口。
package javascript

import (
	"github.com/robertkrimen/otto"
)

// RunJs 在新的 Otto 环境中执行 JavaScript 源码，再调用指定函数并返回结果的字符串形式。
//
// 脚本或调用出错会 panic。该函数没有执行超时，只传入可信且能结束的代码。
func RunJs(content string, functionName string, args ...interface{}) string {
	var err error
	vm := otto.New()
	_, err = vm.Run(content)
	if err != nil {
		panic(err)
	}
	value, err := vm.Call(functionName, nil, args...)
	if err != nil {
		panic(err)
	}
	return value.String()
}
