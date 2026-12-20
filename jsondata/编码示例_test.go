package jsondata_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/jsondata"
)

// 以紧凑的字节格式输出对象。
func ExampleContainer_Bytes() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	fmt.Println(string(doc.Bytes()))
	// Output:
	// {"name":"果"}
}

// 输出紧凑的 JSON 文本。
func ExampleContainer_String() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	fmt.Println(doc.String())
	// Output:
	// {"name":"果"}
}

// 按两格缩进输出 JSON 字节。
func ExampleContainer_BytesIndent() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	fmt.Printf("%q\n", string(doc.BytesIndent("", "  ")))
	// Output:
	// "{\n  \"name\": \"果\"\n}"
}

// 按两格缩进输出 JSON 文本。
func ExampleContainer_StringIndent() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	fmt.Printf("%q\n", doc.StringIndent("", "  "))
	// Output:
	// "{\n  \"name\": \"果\"\n}"
}

// 为编码器配置两格缩进。
func ExampleEncodeOptIndent() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	fmt.Printf("%q\n", string(doc.EncodeJSON(jsondata.EncodeOptIndent("", "  "))))
	// Output:
	// "{\n  \"name\": \"果\"\n}"
}

// 明确开启 HTML 特殊字符转义。
func ExampleEncodeOptHTMLEscape() {
	doc := jsondata.Wrap("<go>")
	fmt.Println(string(doc.EncodeJSON(jsondata.EncodeOptHTMLEscape(true))))
	// Output:
	// "\u003cgo\u003e"
}

// 默认保留尖括号。
func ExampleContainer_EncodeJSON() {
	doc := jsondata.Wrap("<go>")
	fmt.Println(string(doc.EncodeJSON()))
	// Output:
	// "<go>"
}

// 在需要处理编码错误时显式获取返回值。
func ExampleContainer_MarshalJSON() {
	doc := jsondata.Wrap(map[string]interface{}{"name": "果"})
	data, err := doc.MarshalJSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// {"name":"果"}
}
