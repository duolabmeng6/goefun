package jsondoc_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/jsondoc"
)

// 查看初始的空对象。
func ExampleNewEJson() {
	obj := jsondoc.NewEJson()
	text, err := obj.E导出为JSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output:
	// {}
}

// 读取 JSON 对象中的中文名称。
func ExampleEJson_E加载() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载(`{"name":"小林"}`); err != nil {
		panic(err)
	}
	v, err := obj.E取值("name")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 小林
}

// 将一组字段输出为 JSON。
func ExampleEJson_E导出为JSON() {
	obj := jsondoc.NewEJson()
	if err := obj.E置值("name", "小林"); err != nil {
		panic(err)
	}
	text, err := obj.E导出为JSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output:
	// {"name":"小林"}
}

// 通过点路径建立嵌套对象。
func ExampleEJson_E置值() {
	obj := jsondoc.NewEJson()
	if err := obj.E置值("user.city", "深圳"); err != nil {
		panic(err)
	}
	text, err := obj.E导出为JSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output:
	// {"user":{"city":"深圳"}}
}

// 读取数组第二个对象中的字段。
func ExampleEJson_E取值() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载(`{"books":[{"title":"甲"},{"title":"乙"}]}`); err != nil {
		panic(err)
	}
	v, err := obj.E取值("books[1].title")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 乙
}

// 读取带等号和引号的环境配置。
func ExampleEJson_E加载从env配置内容() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从env配置内容("# 设置\nNAME=\"甲=乙\"\nSIZE=3"); err != nil {
		panic(err)
	}
	v, err := obj.E取值("NAME")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 甲=乙
}

// 按节名和键名读取 INI。
func ExampleEJson_E加载从ini配置内容() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从ini配置内容("title=default\n[app]\nname=示例"); err != nil {
		panic(err)
	}
	v, err := obj.E取值("app.name")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 示例
}

// 读取 YAML 门店列表中第一项的名称。
func ExampleEJson_E加载从yaml配置内容() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从yaml配置内容("app:\n  stores:\n    - name: 青禾书店"); err != nil {
		panic(err)
	}
	v, err := obj.E取值("app.stores[0].name")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 青禾书店
}

// 按表名读取 TOML。
func ExampleEJson_E加载从toml配置内容() {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从toml配置内容("[app]\nname=\"示例\""); err != nil {
		panic(err)
	}
	v, err := obj.E取值("app.name")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 示例
}
