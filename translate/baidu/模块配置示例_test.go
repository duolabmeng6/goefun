package baidu_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/translate/baidu"
)

// 查看百度翻译的参数名称，不提交文本。
func ExampleNew百度翻译() {
	svc := baidu.New百度翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [appid secret]
}

// 缺少百度翻译凭据时先处理本地配置错误。
func ExampleE百度翻译_E翻译() {
	svc := baidu.New百度翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE百度翻译_E取初始化参数() {
	svc := baidu.New百度翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [appid secret]
}
