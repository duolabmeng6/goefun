package caiyun_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/translate/caiyun"
)

// 查看彩云小译的参数名称，不提交文本。
func ExampleNew彩云小译() {
	svc := caiyun.New彩云小译("")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Token]
}

// 缺少彩云小译凭据时先处理本地配置错误。
func ExampleE彩云小译_E翻译() {
	svc := caiyun.New彩云小译("")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE彩云小译_E取初始化参数() {
	svc := caiyun.New彩云小译("")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Token]
}
