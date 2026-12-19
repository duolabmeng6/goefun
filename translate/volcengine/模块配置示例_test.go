package volcengine_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/translate/volcengine"
)

// 查看火山翻译的参数名称，不提交文本。
func ExampleNew火山翻译() {
	svc := volcengine.New火山翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [AccessKey SecretKey]
}

// 缺少火山翻译凭据时先处理本地配置错误。
func ExampleE火山翻译_E翻译() {
	svc := volcengine.New火山翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE火山翻译_E取初始化参数() {
	svc := volcengine.New火山翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [AccessKey SecretKey]
}
