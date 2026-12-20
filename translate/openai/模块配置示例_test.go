package openai_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/openai"
)

// 省略模板时使用内置提示词，不提交请求。
func ExampleNewOpenAI翻译() {
	svc := openai.NewOpenAI翻译("", "")
	fmt.Println(svc.Prompt != "")
	// Output:
	// true
}

// 查看服务所需的配置项。
func ExampleOpenAI翻译_E取初始化参数() {
	svc := openai.NewOpenAI翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [prompt openai key]
}

// 缺少OpenAI翻译凭据时先处理本地配置错误。
func ExampleOpenAI翻译_E翻译() {
	svc := openai.NewOpenAI翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 指定模型后把模块注册到翻译服务表。注册过程不发送提示词。
func ExampleOpenAI翻译_E使用模型() {
	svc := openai.NewOpenAI翻译("", "").E使用模型("示例模型")
	reg := translate.New翻译()
	reg.E注册服务("英文翻译", svc)
	fmt.Println(reg.E模块是否存在("英文翻译"))
	// Output:
	// true
}
