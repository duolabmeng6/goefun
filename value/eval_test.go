package value_test

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/value"
)

// 读取英文字母的字节值。
func ExampleE到字节集() {
	fmt.Println(value.E到字节集("Go"))
	// Output:
	// [71 111]
}

// 保留整数的低八位。
func ExampleE到字节() {
	fmt.Println(value.E到字节(257))
	// Output:
	// 1
}

// 解析超过 32 位整数的文本。
func ExampleE到整数64位() {
	fmt.Println(value.E到整数64位("4294967296"))
	// Output:
	// 4294967296
}

// 去掉小数部分。
func ExampleE到整数() {
	fmt.Println(value.E到整数(12.75))
	// Output:
	// 12
}

// 读取带小数的价格。
func ExampleE到数值() {
	fmt.Println(value.E到数值("19.5"))
	// Output:
	// 19.5
}

// 转换布尔值。
func ExampleE到文本() {
	fmt.Println(value.E到文本(true))
	// Output:
	// true
}

// 生成紧凑的数组文本。
func ExampleE到Json() {
	fmt.Println(value.E到Json([]string{"甲", "乙"}))
	// Output:
	// ["甲","乙"]
}

// 把数组按层次排版。
func ExampleE到Json美化() {
	fmt.Printf("%q\n", value.E到Json美化([]int{1, 2}))
	// Output: "[\n    1,\n    2\n]"
}

// TestE到字节集 检查 UTF-8 字节和空串。
func TestE到字节集(t *testing.T) {
	if got, want := value.E到字节集("中"), []byte{228, 184, 173}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got, want := value.E到字节集(""), []byte{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE到字节 验证字节边界。
func TestE到字节(t *testing.T) {
	if got := value.E到字节(255); got != 255 {
		t.Errorf("得到 %v，期望 %v", got, 255)
	}
	if got := value.E到字节(256); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE到整数 核对平台 int 和 int64 在有符号边界、小数和非法文本上的转换。
func TestE到整数(t *testing.T) {
	for _, tc := range []struct {
		input any
		want  int64
	}{
		{"abc", 0}, {"42", 42}, {-1.9, -1},
		{"-2147483649", math.MinInt32 - 1}, {"-2147483648", math.MinInt32},
		{"2147483647", math.MaxInt32}, {"2147483648", math.MaxInt32 + 1},
		{"4294967297", 4294967297}, {int64(4294967297), 4294967297},
		{"-9223372036854775808", math.MinInt64}, {"9223372036854775807", math.MaxInt64},
	} {
		if got := value.E到整数64位(tc.input); got != tc.want {
			t.Errorf("E到整数64位(%#v) 得到 %d，期望 %d", tc.input, got, tc.want)
		}
		if got, want := value.E到整数(tc.input), int(tc.want); got != want {
			t.Errorf("E到整数(%#v) 得到 %d，期望 %d", tc.input, got, want)
		}
	}
}

// TestE到数值 核对负小数和非法文本。
func TestE到数值(t *testing.T) {
	if got := value.E到数值("-2.5"); got != -2.5 {
		t.Errorf("得到 %v，期望 %v", got, -2.5)
	}
	if got := value.E到数值("abc"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE到文本 空值和字节切片按约定处理。
func TestE到文本(t *testing.T) {
	if got := value.E到文本(nil); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := value.E到文本([]byte("甲")); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestE到Json 区分 JSON 空值和编码失败。
func TestE到Json(t *testing.T) {
	if got := value.E到Json(nil); got != "null" {
		t.Errorf("得到 %v，期望 %v", got, "null")
	}
	if got := value.E到Json(make(chan int)); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE到Json美化 检查缩进和无法编码的类型。
func TestE到Json美化(t *testing.T) {
	if got := value.E到Json美化([]int{1}); got != "[\n    1\n]" {
		t.Errorf("得到 %v，期望 %v", got, "[\n    1\n]")
	}
	if got := value.E到Json美化(func() {}); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}
