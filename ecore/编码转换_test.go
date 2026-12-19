package ecore_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 编码短文本并观察填充。
func ExampleBase64编码() {
	fmt.Println(ecore.Base64编码([]byte("Go")))
	// Output:
	// R28=
}

// 还原短文本。
func ExampleBase64解码() {
	fmt.Println(ecore.Base64解码("R28="))
	// Output:
	// Go
}

// 区分空格和加号。
func ExampleURL编码() {
	fmt.Println(ecore.URL编码("go + 中文"))
	// Output:
	// go+%2B+%E4%B8%AD%E6%96%87
}

// 将查询参数还原为原始值。
func ExampleURL解码() {
	fmt.Println(ecore.URL解码("go+%2B+%E4%B8%AD%E6%96%87"))
	// Output:
	// go + 中文
}

// 按已知来源将 GBK 文字读为 UTF-8。
func ExampleE文本编码转换() {
	fmt.Println(ecore.E文本编码转换("\xd6\xd0\xce\xc4", "gbk", "utf-8"))
	// Output:
	// 中文
}

// 检查一份已知的 UTF-8 样本。
func ExampleE编码_是否为gbk() {
	fmt.Println(ecore.E编码_是否为gbk([]byte("中文")))
	// Output:
	// false
}

// 检测中英文混排输入。
func ExampleE编码_是否为utf8() {
	fmt.Println(ecore.E编码_是否为utf8([]byte("Go语言")))
	// Output:
	// true
}

// 还原已知 GBK 编码的文本。
func ExampleE编码_gbk到utf8() {
	fmt.Println(ecore.E编码_gbk到utf8("\xd6\xd0\xce\xc4"))
	// Output:
	// 中文
}

// 读取检测器建议的编码名称。
func ExampleE编码_检测() {
	fmt.Println(ecore.E编码_检测("中文"))
	// Output:
	// utf-8
}

// 组合位掩码，只读取主机和路径。
func ExampleURL解析() {
	字段 := ecore.URL解析("https://example.com:8443/docs?q=go", 2|32)
	fmt.Println(字段["host"], 字段["path"])
	// Output:
	// example.com /docs
}

// 显示“中文”的 GBK 字节。
func ExampleE编码_utf8到gbk() {
	fmt.Printf("%x\n", ecore.E编码_utf8到gbk("中文"))
	// Output:
	// d6d0cec4
}

// E编码 按检测和转换职责组织编码函数，使用同一组样本检查其协作。
var E编码 = struct {
	是否为gbk, 是否为utf8 func([]byte) bool
	检测              func(any) string
}{ecore.E编码_是否为gbk, ecore.E编码_是否为utf8, ecore.E编码_检测}

// TestEncodingSample 检查编码名称与两个判断函数对同一样本的结论一致。
func TestEncodingSample(t *testing.T) {
	for _, s := range []string{"中文", "GoEfun", ecore.E编码_utf8到gbk("测试一下，编码问题，6666666666")} {
		b := []byte(s)
		name := E编码.检测(b)
		if E编码.是否为gbk(b) != (name == "gbk") || E编码.是否为utf8(b) != (name == "utf-8") {
			t.Errorf("样本 %x 的编码判断与 %q 不一致", b, name)
		}
	}
}

// TestBase64编码 核对空输入和单字节的填充。
func TestBase64编码(t *testing.T) {
	if got := ecore.Base64编码(nil); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.Base64编码([]byte{0}); got != "AA==" {
		t.Errorf("得到 %v，期望 %v", got, "AA==")
	}
}

// TestBase64解码 检查非法输入与中文恢复。
func TestBase64解码(t *testing.T) {
	if got := ecore.Base64解码("%%%%"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := ecore.Base64解码("5Lit"); got != "中" {
		t.Errorf("得到 %v，期望 %v", got, "中")
	}
}

// TestURL编码 检查查询值的特殊字符。
func TestURL编码(t *testing.T) {
	if got := ecore.URL编码("a&b=c"); got != "a%26b%3Dc" {
		t.Errorf("得到 %v，期望 %v", got, "a%26b%3Dc")
	}
	if got := ecore.URL编码(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestURL解码 核对加号和不完整的百分号编码。
func TestURL解码(t *testing.T) {
	if got := ecore.URL解码("a+b"); got != "a b" {
		t.Errorf("得到 %v，期望 %v", got, "a b")
	}
	if got := ecore.URL解码("%"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE文本编码转换 检查已知源编码和相同编码。
func TestE文本编码转换(t *testing.T) {
	if got := ecore.E文本编码转换("\xd6\xd0", "gbk", "utf-8"); got != "中" {
		t.Errorf("得到 %v，期望 %v", got, "中")
	}
	if got := ecore.E文本编码转换("中文", "", "utf-8"); got != "中文" {
		t.Errorf("得到 %v，期望 %v", got, "中文")
	}
}

// TestE编码_是否为gbk 确认 UTF-8 样本不会判为 GBK。
func TestE编码_是否为gbk(t *testing.T) {
	if got := ecore.E编码_是否为gbk([]byte("Go语言")); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestE编码_是否为utf8 检查标准 UTF-8 字节。
func TestE编码_是否为utf8(t *testing.T) {
	if got := ecore.E编码_是否为utf8([]byte("中文")); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE编码_gbk到utf8 核对汉字与英文混排。
func TestE编码_gbk到utf8(t *testing.T) {
	if got := ecore.E编码_gbk到utf8("Go\xd6\xd0"); got != "Go中" {
		t.Errorf("得到 %v，期望 %v", got, "Go中")
	}
	if got := ecore.E编码_gbk到utf8(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE编码_检测 核对字节切片与字符串输入。
func TestE编码_检测(t *testing.T) {
	if got := ecore.E编码_检测([]byte("Go语言")); got != "utf-8" {
		t.Errorf("得到 %v，期望 %v", got, "utf-8")
	}
	if got := ecore.E编码_检测("中文"); got != "utf-8" {
		t.Errorf("得到 %v，期望 %v", got, "utf-8")
	}
}

// TestURL解析 检查字段选择、错误 URL 和全字段查询。
func TestURL解析(t *testing.T) {
	if got := ecore.URL解析("https://example.com:8443/docs", 4); len(got) != 1 || got["port"] != "8443" {
		t.Fatalf("端口 %v", got)
	}
	if got := ecore.URL解析("%zz", -1); got != nil {
		t.Fatalf("无效 URL 返回 %v", got)
	}
	if got := ecore.URL解析("https://example.com/a?q=b#c", -1); got["query"] != "q=b" || got["fragment"] != "c" {
		t.Fatalf("字段 %v", got)
	}
}

// TestE编码_utf8到gbk 核对已知编码并验证往返转换。
func TestE编码_utf8到gbk(t *testing.T) {
	s := ecore.E编码_utf8到gbk("Go中")
	if s != "Go\xd6\xd0" || ecore.E编码_gbk到utf8(s) != "Go中" {
		t.Fatalf("GBK 字节 %x", s)
	}
}
