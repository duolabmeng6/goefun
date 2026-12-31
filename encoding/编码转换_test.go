package encoding_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/encoding"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 按已知来源将 GBK 文字读为 UTF-8。
func ExampleE文本编码转换() {
	fmt.Println(encoding.E文本编码转换("\xd6\xd0\xce\xc4", "gbk", "utf-8"))
	// Output:
	// 中文
}

// 检查一份已知的 UTF-8 样本。
func ExampleE编码_是否为gbk() {
	fmt.Println(encoding.E编码_是否为gbk([]byte("中文")))
	// Output:
	// false
}

// 检测中英文混排输入。
func ExampleE编码_是否为utf8() {
	fmt.Println(encoding.E编码_是否为utf8([]byte("Go语言")))
	// Output:
	// true
}

// 还原已知 GBK 编码的文本。
func ExampleE编码_gbk到utf8() {
	fmt.Println(encoding.E编码_gbk到utf8("\xd6\xd0\xce\xc4"))
	// Output:
	// 中文
}

// 读取检测器建议的编码名称。
func ExampleE编码_检测() {
	fmt.Println(encoding.E编码_检测("中文"))
	// Output:
	// utf-8
}

// 显示“中文”的 GBK 字节。
func ExampleE编码_utf8到gbk() {
	fmt.Printf("%x\n", encoding.E编码_utf8到gbk("中文"))
	// Output:
	// d6d0cec4
}

// E编码 按检测和转换职责组织编码函数，使用同一组样本检查其协作。
var E编码 = struct {
	是否为gbk, 是否为utf8 func([]byte) bool
	检测              func(any) string
}{encoding.E编码_是否为gbk, encoding.E编码_是否为utf8, encoding.E编码_检测}

// TestEncodingSample 检查编码名称与两个判断函数对同一样本的结论一致。
func TestEncodingSample(t *testing.T) {
	for _, s := range []string{"中文", "GoEfun", encoding.E编码_utf8到gbk("测试一下，编码问题，6666666666")} {
		b := []byte(s)
		name := E编码.检测(b)
		if E编码.是否为gbk(b) != (name == "gbk") || E编码.是否为utf8(b) != (name == "utf-8") {
			t.Errorf("样本 %x 的编码判断与 %q 不一致", b, name)
		}
	}
}

// TestE文本编码转换 检查已知源编码和相同编码。
func TestE文本编码转换(t *testing.T) {
	testcheck.Equal(t, encoding.E文本编码转换("\xd6\xd0", "gbk", "utf-8"), "中")
	testcheck.Equal(t, encoding.E文本编码转换("中文", "", "utf-8"), "中文")
	testcheck.Equal(t, encoding.E文本编码转换("\xff\xfeA\x00", "UTF-16LE", "utf-8"), "A")
	testcheck.Equal(t, encoding.E文本编码转换("\ufeff中", "utf-8", "gbk"), "\xd6\xd0")
	testcheck.Equal(t, encoding.E文本编码转换("\ufeff😀", "utf-8", "gbk"), "\ufeff😀")
	testcheck.Equal(t, encoding.E文本编码转换("\ufeff中", "UTF-8", "utf-8"), "\ufeff中")
}

// TestE编码_是否为gbk 确认 UTF-8 样本不会判为 GBK。
func TestE编码_是否为gbk(t *testing.T) {
	testcheck.Equal(t, encoding.E编码_是否为gbk([]byte("Go语言")), false)
}

// TestE编码_是否为utf8 检查标准 UTF-8 字节。
func TestE编码_是否为utf8(t *testing.T) {
	testcheck.Equal(t, encoding.E编码_是否为utf8([]byte("中文")), true)
	testcheck.Equal(t, encoding.E编码_是否为utf8([]byte("\ufeff中文")), true)
}

// TestE编码_gbk到utf8 核对汉字与英文混排。
func TestE编码_gbk到utf8(t *testing.T) {
	testcheck.Equal(t, encoding.E编码_gbk到utf8("Go\xd6\xd0"), "Go中")
	testcheck.Equal(t, encoding.E编码_gbk到utf8(""), "")
}

// TestE编码_检测 核对字节切片与字符串输入。
func TestE编码_检测(t *testing.T) {
	testcheck.Equal(t, encoding.E编码_检测([]byte("Go语言")), "utf-8")
	testcheck.Equal(t, encoding.E编码_检测("中文"), "utf-8")
}

// TestE编码_utf8到gbk 核对已知编码并验证往返转换。
func TestE编码_utf8到gbk(t *testing.T) {
	s := encoding.E编码_utf8到gbk("Go中")
	testcheck.Requiref(t, s == "Go\xd6\xd0" && encoding.E编码_gbk到utf8(s) == "Go中", "GBK 字节 %x", s)
}

// TestTranscodeRoundtrip 验证目标端编码、未知字符集和含英文的 GBK 文本回读。
func TestTranscodeRoundtrip(t *testing.T) {
	s := "Go中文"
	raw := encoding.E文本编码转换(s, "utf-8", "gbk")
	testcheck.Requiref(t, raw == "Go\xd6\xd0\xce\xc4" && encoding.E文本编码转换(raw, "GBK", "UTF-8") == s, "转换结果为 %x", raw)
	if encoding.E文本编码转换(s, "unknown", "utf-8") != s || encoding.E文本编码转换(s, "utf-8", "unknown") != s {
		t.Fatal("未知编码不应破坏原数据")
	}
}
