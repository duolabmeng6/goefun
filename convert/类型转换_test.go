package convert_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// 查看字符串的原始字节。
func ExampleE到字节集() {
	fmt.Println(convert.E到字节集("Go"))
	// Output:
	// [71 111]
}

// 把整数转换成字节。
func ExampleE到字节() {
	fmt.Println(convert.E到字节(65))
	// Output:
	// 65
}

// 去掉数值文本的小数部分。
func ExampleE到整数() {
	fmt.Println(convert.E到整数("123.123"))
	fmt.Println(convert.E到整数("1.999999999999999999e2"))
	// Output:
	// 123
	// 199
}

// 读取带小数部分的文本。
func ExampleE到数值() {
	fmt.Println(convert.E到数值("12.5"))
	// Output:
	// 12.5
}

// 把整数加入文本。
func ExampleE到文本() {
	fmt.Println(convert.E到文本(123))
	// Output:
	// 123
}

// 将映射中的年龄字段转为整数。
func ExampleE到结构体() {
	var 用户 struct {
		Name string
		Age  int
	}
	err := convert.E到结构体(map[string]any{"Name": "小林", "Age": "28"}, &用户)
	if err != nil {
		panic(err)
	}
	fmt.Println(用户.Name, 用户.Age)
	// Output:
	// 小林 28
}

// TestE到字节集 核对中文的 UTF-8 字节和空串。
func TestE到字节集(t *testing.T) {
	if got, want := convert.E到字节集("中"), []byte{0xe4, 0xb8, 0xad}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got, want := convert.E到字节集(""), []byte{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE到字节 核对保留低八位的行为。
func TestE到字节(t *testing.T) {
	if got := convert.E到字节(257); got != 1 {
		t.Errorf("得到 %v，期望 %v", got, 1)
	}
	if got := convert.E到字节(65); got != 65 {
		t.Errorf("得到 %v，期望 %v", got, 65)
	}
}

// TestE到整数 核对负值向零截断和无法识别的输入。
func TestE到整数(t *testing.T) {
	if got := convert.E到整数(-12.8); got != -12 {
		t.Errorf("得到 %v，期望 %v", got, -12)
	}
	if got := convert.E到整数("bad"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE到数值 验证十进制小数和错误输入。
func TestE到数值(t *testing.T) {
	if got := convert.E到数值("123.123"); got != 123.123 {
		t.Errorf("得到 %v，期望 %v", got, 123.123)
	}
	if got := convert.E到数值("bad"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE到文本 检查 nil 和字节切片。
func TestE到文本(t *testing.T) {
	if got := convert.E到文本(nil); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := convert.E到文本([]byte("甲")); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestE到结构体 验证映射赋值和非指针错误。
func TestE到结构体(t *testing.T) {
	var dst struct{ Count int }
	src := map[string]any{"Count": "12"}
	if err := convert.E到结构体(src, &dst); err != nil || dst.Count != 12 {
		t.Fatalf("转换结果 %+v，错误 %v", dst, err)
	}
	if err := convert.E到结构体(src, dst); err == nil {
		t.Fatal("非指针目标应报告错误")
	}
}
