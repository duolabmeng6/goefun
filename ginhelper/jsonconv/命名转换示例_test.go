package jsonconv_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/ginhelper/jsonconv"
)

// 在大写字母前插入下划线。
func ExampleCamel2Case() {
	fmt.Println(jsonconv.Camel2Case("UserName"))
	// Output:
	// user_name
}

// 从下划线名称得到大驼峰名称。
func ExampleCase2Camel() {
	fmt.Println(jsonconv.Case2Camel("user_name"))
	// Output:
	// UserName
}

// 大写英文名称的首字母。
func ExampleUcfirst() {
	fmt.Println(jsonconv.Ucfirst("server"))
	// Output:
	// Server
}

// 小写英文名称的首字母。
func ExampleLcfirst() {
	fmt.Println(jsonconv.Lcfirst("Server"))
	// Output:
	// server
}

// 只改变字段名，保留字符串内容。
func ExampleJsonCamelCase_MarshalJSON() {
	v := jsonconv.JsonCamelCase{Value: map[string]string{"user_id": "idValue"}}
	b, err := v.MarshalJSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// {"userId":"idValue"}
}

// 只改变字段名，保留字符串内容。
func ExampleJsonSnakeCase_MarshalJSON() {
	v := jsonconv.JsonSnakeCase{Value: map[string]string{"userId": "idValue"}}
	b, err := v.MarshalJSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// {"user_id":"idValue"}
}

// 新缓冲区的初始长度为零。
func ExampleNewBuffer() {
	b := jsonconv.NewBuffer()
	fmt.Println(b.Len())
	// Output:
	// 0
}

// 链式追加字符串、整数和汉字。
func ExampleBuffer_Append() {
	b := jsonconv.NewBuffer()
	b.Append("第").Append(3).Append('页')
	fmt.Println(b.String())
	// Output:
	// 第3页
}
