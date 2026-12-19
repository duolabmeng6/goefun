package aliyun_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/translate/aliyun"
)

// 查看阿里云翻译的参数名称，不提交文本。
func ExampleNew阿里云翻译() {
	svc := aliyun.New阿里云翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Access Key ID Access Key Secret]
}

// 缺少阿里云翻译凭据时先处理本地配置错误。
func ExampleE阿里云翻译_E翻译() {
	svc := aliyun.New阿里云翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看初始化所需的参数名，输出中不含凭据。
func ExampleE阿里云翻译_E取初始化参数() {
	svc := aliyun.New阿里云翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Access Key ID Access Key Secret]
}
