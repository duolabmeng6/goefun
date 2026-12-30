package convert_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 把整数写成小写十六进制。
func ExampleE取十六进制文本() {
	fmt.Println(convert.E取十六进制文本(255))
	// Output:
	// ff
}

// 查看文件权限的八进制形式。
func ExampleE取八进制文本() {
	fmt.Println(convert.E取八进制文本(493))
	// Output:
	// 755
}

// 用前缀指定进制。
func ExampleE十六进制() {
	fmt.Println(convert.E十六进制("0xff"))
	// Output:
	// 255
}

// 从二进制文本得到十进制整数。
func ExampleE二进制() {
	fmt.Println(convert.E二进制("1010"))
	// Output:
	// 10
}

// TestE取十六进制文本 检查零和负值。
func TestE取十六进制文本(t *testing.T) {
	testcheck.Equal(t, convert.E取十六进制文本(0), "0")
	testcheck.Equal(t, convert.E取十六进制文本(-31), "-1f")
}

// TestE取八进制文本 检查非零数字和负号。
func TestE取八进制文本(t *testing.T) {
	testcheck.Equal(t, convert.E取八进制文本(8), "10")
	testcheck.Equal(t, convert.E取八进制文本(-9), "-11")
}

// TestE十六进制 比较有前缀、无前缀和语法错误的输入。
func TestE十六进制(t *testing.T) {
	testcheck.Equal(t, convert.E十六进制("0x10"), 16)
	testcheck.Equal(t, convert.E十六进制("10"), 10)
	testcheck.Equal(t, convert.E十六进制("ff"), 0)
}

// TestE二进制 检查负值与非二进制字符。
func TestE二进制(t *testing.T) {
	testcheck.Equal(t, convert.E二进制("-11"), -3)
	testcheck.Equal(t, convert.E二进制("112"), 0)
}
