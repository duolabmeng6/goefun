package jsondata_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v3/jsondata"
)

// 从一个空对象开始。
func ExampleNew() {
	doc := jsondata.New()
	fmt.Println(doc)
	// Output:
	// {}
}

// 包装内存中的 Go 切片。
func ExampleWrap() {
	doc := jsondata.Wrap([]interface{}{"中文", 2})
	fmt.Println(doc)
	// Output:
	// ["中文",2]
}

// 解析完整文档并取出项目名。
func ExampleParseJSON() {
	doc, err := jsondata.ParseJSON([]byte(`{"name":"GoEfun"}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.GetString("name"))
	// Output:
	// GoEfun
}

// 从读取器中解码首个 JSON 值。
func ExampleParseJSONBuffer() {
	v, err := jsondata.ParseJSONBuffer(strings.NewReader(`[1,2]`))
	if err != nil {
		panic(err)
	}
	fmt.Println(v.Index(1))
	// Output:
	// 2
}

// 用 json.Number 保留长整数的十进制写法。
func ExampleParseJSONDecoder() {
	decoder := json.NewDecoder(strings.NewReader("9007199254740993"))
	decoder.UseNumber()
	v, err := jsondata.ParseJSONDecoder(decoder)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T %v\n", v.Data(), v.Data())
	// Output:
	// json.Number 9007199254740993
}

// 从临时配置文件读取语言选项。
func ExampleParseJSONFile() {
	dir, err := os.MkdirTemp("", "config-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "config.json")
	if err = os.WriteFile(file, []byte(`{"lang":"zh"}`), 0600); err != nil {
		panic(err)
	}
	doc, err := jsondata.ParseJSONFile(file)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.GetString("lang"))
	// Output:
	// zh
}
