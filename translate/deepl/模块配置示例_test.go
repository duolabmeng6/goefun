package deepl_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/translate/deepl"
)

// 从服务初始化的语言表获取英语编码。
func ExampleNewDeepL免费翻译() {
	svc := deepl.NewDeepL免费翻译()
	fmt.Println(svc.E语言转转换键值["English"])
	// Output:
	// en
}

// 检查免配置模块的参数数量。
func ExampleDeepL免费翻译_E取初始化参数() {
	svc := deepl.NewDeepL免费翻译()
	fmt.Println(len(svc.E取初始化参数()))
	// Output:
	// 0
}

// 从服务初始化的语言表获取英语编码。
func ExampleNewDeepL翻译() {
	svc := deepl.NewDeepL翻译("")
	fmt.Println(svc.E语言转转换键值["English"])
	// Output:
	// en
}

// 查看服务所需的配置项。
func ExampleDeepL翻译_E取初始化参数() {
	svc := deepl.NewDeepL翻译("")
	fmt.Println(svc.E取初始化参数())
	// Output:
	// [AuthKey]
}
