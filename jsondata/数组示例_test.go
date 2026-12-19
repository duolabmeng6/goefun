package jsondata_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/jsondata"
)

// 分别指定路径段，将列表整体作为一项追加。
func ExampleContainer_ArrayAppend() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayAppend([]interface{}{2, 3}, "a", "items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[1,[2,3]]}}
}

// 分别指定路径段，将列表展开后逐项追加。
func ExampleContainer_ArrayConcat() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayConcat([]interface{}{2, 3}, "a", "items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[1,2,3]}}
}

// 分别指定路径段，移除列表的第一项。
func ExampleContainer_ArrayRemove() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayRemove(0, "a", "items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[]}}
}

// 分别指定路径段，读取列表的第一项。
func ExampleContainer_ArrayElement() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	v, err := doc.ArrayElement(0, "a", "items")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 分别指定路径段，取得数组当前长度。
func ExampleContainer_ArrayCount() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	v, err := doc.ArrayCount("a", "items")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 用点分路径将列表整体作为一项追加。
func ExampleContainer_ArrayAppendP() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayAppendP([]interface{}{2, 3}, "a.items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[1,[2,3]]}}
}

// 用点分路径将列表展开后逐项追加。
func ExampleContainer_ArrayConcatP() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayConcatP([]interface{}{2, 3}, "a.items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[1,2,3]}}
}

// 用点分路径移除列表的第一项。
func ExampleContainer_ArrayRemoveP() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	if err := doc.ArrayRemoveP(0, "a.items"); err != nil {
		panic(err)
	}
	fmt.Println(doc)
	// Output:
	// {"a":{"items":[]}}
}

// 用点分路径读取列表的第一项。
func ExampleContainer_ArrayElementP() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	v, err := doc.ArrayElementP(0, "a.items")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 用点分路径取得数组当前长度。
func ExampleContainer_ArrayCountP() {
	doc, err := jsondata.ParseJSON([]byte(`{"a":{"items":[1]}}`))
	if err != nil {
		panic(err)
	}
	v, err := doc.ArrayCountP("a.items")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}
