package etranslation_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/etranslation"
)

// 从服务初始化的语言表获取英语编码。
func ExampleNewDeepL免费翻译() {
	svc := etranslation.NewDeepL免费翻译()
	fmt.Println(svc.E语言转转换键值["English"])
	// Output:
	// en
}

// 检查免配置模块的参数数量。
func ExampleDeepL免费翻译_E取初始化参数() {
	svc := etranslation.NewDeepL免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 从服务初始化的语言表获取英语编码。
func ExampleNewDeepL翻译() {
	svc := etranslation.NewDeepL翻译("")
	fmt.Println(svc.E语言转转换键值["English"])
	// Output:
	// en
}

// 查看服务所需的配置项。
func ExampleDeepL翻译_E取初始化参数() {
	svc := etranslation.NewDeepL翻译("")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [AuthKey]
}

// 省略模板时使用内置提示词，不提交请求。
func ExampleNewOpenAI翻译() {
	svc := etranslation.NewOpenAI翻译("", "")
	fmt.Println(svc.Prompt != "")
	// Output:
	// true
}

// 查看服务所需的配置项。
func ExampleOpenAI翻译_E取初始化参数() {
	svc := etranslation.NewOpenAI翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [prompt openai key]
}

// 缺少OpenAI翻译凭据时先处理本地配置错误。
func ExampleOpenAI翻译_E翻译() {
	svc := etranslation.NewOpenAI翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看彩云小译的参数名称，不提交文本。
func ExampleNew彩云小译() {
	svc := etranslation.New彩云小译("")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Token]
}

// 缺少彩云小译凭据时先处理本地配置错误。
func ExampleNew彩云小译_config() {
	svc := etranslation.New彩云小译("")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 检查必应免费翻译无需额外配置的约定。
func ExampleNew必应免费翻译() {
	svc := etranslation.New必应免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 检查搜狗免费翻译无需额外配置的约定。
func ExampleNew搜狗免费翻译() {
	svc := etranslation.New搜狗免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看有道翻译的参数名称，不提交文本。
func ExampleNew有道翻译() {
	svc := etranslation.New有道翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [appKey appSecret]
}

// 缺少有道翻译凭据时先处理本地配置错误。
func ExampleNew有道翻译_config() {
	svc := etranslation.New有道翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 查看火山翻译的参数名称，不提交文本。
func ExampleNew火山翻译() {
	svc := etranslation.New火山翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [AccessKey SecretKey]
}

// 缺少火山翻译凭据时先处理本地配置错误。
func ExampleNew火山翻译_config() {
	svc := etranslation.New火山翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 检查爱词霸免费翻译无需额外配置的约定。
func ExampleNew爱词霸免费翻译() {
	svc := etranslation.New爱词霸免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看百度翻译的参数名称，不提交文本。
func ExampleNew百度翻译() {
	svc := etranslation.New百度翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [appid secret]
}

// 缺少百度翻译凭据时先处理本地配置错误。
func ExampleNew百度翻译_config() {
	svc := etranslation.New百度翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 检查系统翻译无需额外配置的约定。
func ExampleNew系统翻译() {
	svc := etranslation.New系统翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看腾讯翻译的参数名称，不提交文本。
func ExampleNew腾讯翻译() {
	svc := etranslation.New腾讯翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [SecretId SecretKey]
}

// 缺少腾讯翻译凭据时先处理本地配置错误。
func ExampleNew腾讯翻译_config() {
	svc := etranslation.New腾讯翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 检查阿里云免费翻译无需额外配置的约定。
func ExampleNew阿里云免费翻译() {
	svc := etranslation.New阿里云免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 查看阿里云翻译的参数名称，不提交文本。
func ExampleNew阿里云翻译() {
	svc := etranslation.New阿里云翻译("", "")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [Access Key ID Access Key Secret]
}

// 缺少阿里云翻译凭据时先处理本地配置错误。
func ExampleNew阿里云翻译_config() {
	svc := etranslation.New阿里云翻译("", "")
	_, err := svc.E翻译("hello", "en_US", "zh_CN")
	fmt.Println(err != nil)
	// Output:
	// true
}
