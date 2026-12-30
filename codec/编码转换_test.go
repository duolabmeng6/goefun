package codec_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/codec"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 编码短文本并观察填充。
func ExampleBase64编码() {
	fmt.Println(codec.Base64编码([]byte("Go")))
	// Output:
	// R28=
}

// 还原短文本。
func ExampleBase64解码() {
	fmt.Println(codec.Base64解码("R28="))
	// Output:
	// Go
}

// 区分空格和加号。
func ExampleURL编码() {
	fmt.Println(codec.URL编码("go + 中文"))
	// Output:
	// go+%2B+%E4%B8%AD%E6%96%87
}

// 将查询参数还原为原始值。
func ExampleURL解码() {
	fmt.Println(codec.URL解码("go+%2B+%E4%B8%AD%E6%96%87"))
	// Output:
	// go + 中文
}

// 组合位掩码，只读取主机和路径。
func ExampleURL解析() {
	字段 := codec.URL解析("https://example.com:8443/docs?q=go", 2|32)
	fmt.Println(字段["host"], 字段["path"])
	// Output:
	// example.com /docs
}

// TestBase64编码 核对空输入和单字节的填充。
func TestBase64编码(t *testing.T) {
	testcheck.Equal(t, codec.Base64编码(nil), "")
	testcheck.Equal(t, codec.Base64编码([]byte{0}), "AA==")
}

// TestBase64解码 检查非法输入与中文恢复。
func TestBase64解码(t *testing.T) {
	testcheck.Equal(t, codec.Base64解码("%%%%"), "")
	testcheck.Equal(t, codec.Base64解码("5Lit"), "中")
}

// TestURL编码 检查查询值的特殊字符。
func TestURL编码(t *testing.T) {
	testcheck.Equal(t, codec.URL编码("a&b=c"), "a%26b%3Dc")
	testcheck.Equal(t, codec.URL编码(""), "")
}

// TestURL解码 核对加号和不完整的百分号编码。
func TestURL解码(t *testing.T) {
	testcheck.Equal(t, codec.URL解码("a+b"), "a b")
	testcheck.Equal(t, codec.URL解码("%"), "")
}

// TestURL解析 检查字段选择、错误 URL 和全字段查询。
func TestURL解析(t *testing.T) {
	if got := codec.URL解析("https://example.com:8443/docs", 4); len(got) != 1 || got["port"] != "8443" {
		t.Fatalf("端口 %v", got)
	}
	if got := codec.URL解析("%zz", -1); got != nil {
		t.Fatalf("无效 URL 返回 %v", got)
	}
	if got := codec.URL解析("https://example.com/a?q=b#c", -1); got["query"] != "q=b" || got["fragment"] != "c" {
		t.Fatalf("字段 %v", got)
	}
}
