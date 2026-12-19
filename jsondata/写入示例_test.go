package jsondata_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/jsondata"
)

// 依次指定路径段来写入。
func ExampleContainer_Set() {
	doc := jsondata.New()
	_, err := doc.Set(1, "a", "b")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"b":1}}
}

// 用一个点分路径写入嵌套值。
func ExampleContainer_SetP() {
	doc := jsondata.New()
	_, err := doc.SetP(1, "a.b")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"b":1}}
}

// 替换数组中第一个占位值。
func ExampleContainer_SetIndex() {
	doc := jsondata.Wrap([]interface{}{nil})
	_, err := doc.SetIndex("梨", 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// ["梨"]
}

// 用指针在键名中保留斜线。
func ExampleContainer_SetJSONPointer() {
	doc := jsondata.New()
	_, err := doc.SetJSONPointer(1, "/a~1b")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a/b":1}
}

// 新建空的配置对象。
func ExampleContainer_Object() {
	doc := jsondata.New()
	_, err := doc.Object("config")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"config":{}}
}

// 在用户节点下创建配置对象。
func ExampleContainer_ObjectP() {
	doc := jsondata.New()
	_, err := doc.ObjectP("user.config")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"user":{"config":{}}}
}

// 将数组首项换成空对象。
func ExampleContainer_ObjectI() {
	doc := jsondata.Wrap([]interface{}{nil})
	_, err := doc.ObjectI(0)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// [{}]
}

// 为列表字段初始化空数组。
func ExampleContainer_Array() {
	doc := jsondata.New()
	_, err := doc.Array("items")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"items":[]}
}

// 在嵌套对象中创建空数组。
func ExampleContainer_ArrayP() {
	doc := jsondata.New()
	_, err := doc.ArrayP("cart.items")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"cart":{"items":[]}}
}

// 将数组首项换成空数组。
func ExampleContainer_ArrayI() {
	doc := jsondata.Wrap([]interface{}{nil})
	_, err := doc.ArrayI(0)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// [[]]
}

// 为两个条目预留位置。
func ExampleContainer_ArrayOfSize() {
	doc := jsondata.New()
	_, err := doc.ArrayOfSize(2, "items")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"items":[null,null]}
}

// 在嵌套列表预留两个位置。
func ExampleContainer_ArrayOfSizeP() {
	doc := jsondata.New()
	_, err := doc.ArrayOfSizeP(2, "cart.items")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"cart":{"items":[null,null]}}
}

// 创建一行两列的空表格。
func ExampleContainer_ArrayOfSizeI() {
	doc := jsondata.Wrap([]interface{}{nil})
	_, err := doc.ArrayOfSizeI(2, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// [[null,null]]
}

// 按路径段删除临时字段。
func ExampleContainer_Delete() {
	doc := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 1}})
	if err := doc.Delete("a", "b"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{}}
}

// 按点分路径删除临时字段。
func ExampleContainer_DeleteP() {
	doc := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 1}})
	if err := doc.DeleteP("a.b"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{}}
}

// 合并同名标量时保留两个值。
func ExampleContainer_Merge() {
	doc := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 1}})
	other := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 2}})
	if err := doc.Merge(other); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"b":[1,2]}}
}

// 合并时通过回调让传入值覆盖原值。
func ExampleContainer_MergeFn() {
	doc := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 1}})
	other := jsondata.Wrap(map[string]interface{}{"a": map[string]interface{}{"b": 2}})
	if err := doc.MergeFn(other, func(_, src interface{}) interface{} { return src }); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"b":2}}
}
