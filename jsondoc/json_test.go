package jsondoc_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/jsondoc"
)

// 从数组中提取一个文本字段。
func ExampleJson解析文本() {
	fmt.Println(jsondoc.Json解析文本(`{"items":["甲","乙"]}`, "items.1"))
	// Output:
	// 乙
}

// 区分零值字段和缺失字段。
func ExampleJson解析() {
	v := jsondoc.Json解析(`{"count":0}`, "count")
	fmt.Println(v.Exists(), v.Int())
	// Output:
	// true 0
}

// 编码嵌套数据。
func ExampleE到Json() {
	fmt.Println(jsondoc.E到Json(map[string]any{"ids": []int{1, 2}}))
	// Output:
	// {"ids":[1,2]}
}

// 用带引号的输出显示换行和缩进。
func ExampleJson美化() {
	fmt.Printf("%q\n", jsondoc.Json美化([]int{1}))
	// Output:
	// "[\n    1\n]"
}

// TestJson解析文本 核对嵌套路径和缺失字段。
func TestJson解析文本(t *testing.T) {
	testcheck.Equal(t, jsondoc.Json解析文本(`{"a":{"b":42}}`, "a.b"), "42")
	testcheck.Equal(t, jsondoc.Json解析文本("{}", "x"), "")
}

// TestJson解析 验证存在但为空的文本字段。
func TestJson解析(t *testing.T) {
	const data = `{"x":""}`
	testcheck.Requiref(t, jsondoc.Json解析(data, "x").Exists() && !jsondoc.Json解析(data, "y").Exists(), "缺失键与空值未正确区分")
}

// TestE到Json 检查空值和编码失败。
func TestE到Json(t *testing.T) {
	testcheck.Equal(t, jsondoc.E到Json(nil), "null")
	testcheck.Equal(t, jsondoc.E到Json(func() {}), "")
}

// TestJson美化 核对四空格缩进和不支持的类型。
func TestJson美化(t *testing.T) {
	testcheck.Equal(t, jsondoc.Json美化([]int{1}), "[\n    1\n]")
	testcheck.Equal(t, jsondoc.Json美化(make(chan int)), "")
}
