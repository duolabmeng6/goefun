package translate_test

import (
	"fmt"
	"sort"

	"github.com/duolabmeng6/goefun/v3/translate"
	"github.com/duolabmeng6/goefun/v3/translate/deepl"
	"github.com/duolabmeng6/goefun/v3/translate/system"
)

// 含假名与汉字时优先识别日文。
func ExampleE内容语言类型检测() {
	fmt.Println(translate.E内容语言类型检测("東京です"))
	// Output:
	// ja_JP
}

// 把区域代号转为中文显示名称。
func ExampleE简写转中文() {
	fmt.Println(translate.E简写转中文("ko_KR"))
	// Output:
	// 韩文
}

// 重复获取语言列表会得到同一个实例。
func ExampleNew语言列表() {
	list := translate.New语言列表()
	fmt.Println(list == translate.New语言列表())
	// Output:
	// true
}

// 在内置语言表中查找日文的区域标识。
func ExampleG语言列表_E获取全部语言() {
	list := translate.New语言列表()
	for _, item := range list.E获取全部语言() {
		if item.EnglishName == "Japanese" {
			fmt.Println(item.LocaleIdentifier)
			break
		}
	}
	// Output:
	// ja_JP
}

// 获取首个语言选择项的名称与值。
func ExampleG语言列表_E取全部名称对照数组() {
	list := translate.New语言列表()
	option := list.E取全部名称对照数组()[0]
	fmt.Println(option.Name, option.Value)
	// Output:
	// 🌐自动检测 auto
}

// 用英文名称映射服务识别的简写。
func ExampleG语言列表_E从区域标识取接口标识() {
	list := translate.New语言列表()
	mapping := map[string]string{"English": "en"}
	fmt.Println(list.E从区域标识取接口标识("en_US", mapping))
	// Output:
	// en
}

// 新建的服务表初始为空。
func ExampleNew翻译() {
	reg := translate.New翻译()
	fmt.Println(len(reg.E列出翻译模块()))
	// Output:
	// 0
}

// 添加一个服务配置，注册阶段不发请求。
func ExampleE翻译_E注册服务() {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	fmt.Println(reg.E模块是否存在("demo"))
	// Output:
	// true
}

// 查询已注册服务所需的参数。
func ExampleE翻译_E取翻译模块() {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	if svc := reg.E取翻译模块("demo"); svc != nil {
		fmt.Println(svc.E取初始化参数())
	}
	// Output:
	// [AuthKey]
}

// 分别检查已注册和未注册的名称。
func ExampleE翻译_E模块是否存在() {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	fmt.Println(reg.E模块是否存在("demo"), reg.E模块是否存在("other"))
	// Output:
	// true false
}

// 按名称排序以获得稳定的显示顺序。
func ExampleE翻译_E列出翻译模块() {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	reg.E注册服务("local", system.New系统翻译())
	items := reg.E列出翻译模块()
	sort.Strings(items)
	fmt.Println(items)
	// Output:
	// [demo local]
}

// 显示服务名和参数名，不读取凭据。
func ExampleE翻译_E列出翻译模块和初始化参数() {
	reg := translate.New翻译()
	reg.E注册服务("demo", deepl.NewDeepL翻译(""))
	for _, item := range reg.E列出翻译模块和初始化参数() {
		fmt.Println(item.Name, item.Params)
	}
	// Output:
	// demo [AuthKey]
}
