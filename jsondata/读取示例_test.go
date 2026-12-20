package jsondata_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/duolabmeng6/goefun/v2/jsondata"
)

// 还原 JSON 指针中的斜线和波浪号。
func ExampleJSONPointerToSlice() {
	v, err := jsondata.JSONPointerToSlice("/a~1b/~0c")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// [a/b ~c]
}

// 键名里的点使用 ~1 表示。
func ExampleDotPathToSlice() {
	fmt.Println(jsondata.DotPathToSlice("a~1b.name"))
	// Output:
	// [a.b name]
}

// 沿点分路径读取名称。
func ExampleContainer_GetString() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"名称": "梨"}})
	fmt.Println(doc.GetString("商品.名称"))
	// Output:
	// 梨
}

// 获取字符串形式的商品名称。
func ExampleContainer_E取文本() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"名称": "梨"}})
	fmt.Println(doc.E取文本("商品.名称"))
	// Output:
	// 梨
}

// 直接包装 int64 以保留 Go 类型。
func ExampleContainer_GetInt() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"数量": int64(8)}})
	fmt.Println(doc.GetInt("商品.数量"))
	// Output:
	// 8
}

// 读取明确写入为 int64 的数量。
func ExampleContainer_E取值() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"数量": int64(8)}})
	fmt.Println(doc.E取值("商品.数量"))
	// Output:
	// 8
}

// 从默认解码的 JSON 对象读取整数。
func ExampleContainer_E取值_number() {
	doc, err := jsondata.ParseJSON([]byte(`{"数量":8}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.E取值("数量"))
	// Output:
	// 8
}

// 用 UseNumber 保留超过 53 位的十进制整数字面量。
func ExampleContainer_GetInt_large() {
	dec := json.NewDecoder(strings.NewReader(`{"编号":9007199254740993}`))
	dec.UseNumber()
	doc, err := jsondata.ParseJSONDecoder(dec)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.GetInt("编号"))
	// Output:
	// 9007199254740993
}

// 读取已启用的布尔开关。
func ExampleContainer_GetBool() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"启用": true}})
	fmt.Println(doc.GetBool("商品.启用"))
	// Output:
	// true
}

// 查询开关是否已启用。
func ExampleContainer_E取逻辑值() {
	doc := jsondata.Wrap(map[string]interface{}{"商品": map[string]interface{}{"启用": true}})
	fmt.Println(doc.E取逻辑值("商品.启用"))
	// Output:
	// true
}

// 把十进制字符串解析成整数。
func ExampleContainer_ToInt() {
	doc := jsondata.Wrap("42")
	fmt.Println(doc.ToInt())
	// Output:
	// 42
}

// 取出不含 JSON 引号的文本。
func ExampleContainer_ToString() {
	doc := jsondata.Wrap("中文")
	fmt.Println(doc.ToString())
	// Output:
	// 中文
}

// 按原顺序访问数组的所有子项。
func ExampleContainer_GetArrayAllData() {
	doc, err := jsondata.ParseJSON([]byte(`{"items":["茶","梨"]}`))
	if err != nil {
		panic(err)
	}
	for _, item := range doc.GetArrayAllData("items") {
		fmt.Println(item.Data())
	}
	// Output:
	// 茶
	// 梨
}

// 统计购物单中的条目数。
func ExampleContainer_GetArrayCount() {
	doc, err := jsondata.ParseJSON([]byte(`{"items":["茶","梨"]}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.GetArrayCount("items"))
	// Output:
	// 2
}

// 直接读取 Go 原值。
func ExampleContainer_Data() {
	doc := jsondata.Wrap(true)
	fmt.Println(doc.Data())
	// Output:
	// true
}

// 遍历数组中的所有名称。
func ExampleContainer_Search() {
	doc, err := jsondata.ParseJSON([]byte(`{"rows":[{"id":1},{"id":2}]}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.Search("rows", "*", "id"))
	// Output:
	// [1,2]
}

// 用简写形式查找第二项。
func ExampleContainer_S() {
	doc, err := jsondata.ParseJSON([]byte(`{"items":["茶","梨"]}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.S("items", "1").Data())
	// Output:
	// 梨
}

// 使用点分路径定位数组首项。
func ExampleContainer_Path() {
	doc, err := jsondata.ParseJSON([]byte(`{"items":["茶","梨"]}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.Path("items.0").Data())
	// Output:
	// 茶
}

// 读取键名含斜线的字段。
func ExampleContainer_JSONPointer() {
	doc := jsondata.Wrap(map[string]interface{}{"a/b": "ok"})
	v, err := doc.JSONPointer("/a~1b")
	if err != nil {
		panic(err)
	}
	fmt.Println(v.Data())
	// Output:
	// ok
}

// 区分显式空值和未提供的字段。
func ExampleContainer_Exists() {
	doc, err := jsondata.ParseJSON([]byte(`{"value":null}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.Exists("value"), doc.Exists("other"))
	// Output:
	// true false
}

// 用点分路径检查数组下标。
func ExampleContainer_ExistsP() {
	doc, err := jsondata.ParseJSON([]byte(`{"items":["茶","梨"]}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.ExistsP("items.1"), doc.ExistsP("items.2"))
	// Output:
	// true false
}

// 数组下标从零开始。
func ExampleContainer_Index() {
	doc := jsondata.Wrap([]interface{}{"茶", "梨"})
	fmt.Println(doc.Index(0).Data())
	// Output:
	// 茶
}

// 依次读取数组子节点。
func ExampleContainer_Children() {
	doc := jsondata.Wrap([]interface{}{"茶", "梨"})
	fmt.Println(doc.Children()[1].Data())
	// Output:
	// 梨
}

// 按名称选择对象的直接子节点。
func ExampleContainer_ChildrenMap() {
	doc := jsondata.Wrap(map[string]interface{}{"语言": "中文"})
	fmt.Println(doc.ChildrenMap()["语言"].Data())
	// Output:
	// 中文
}
