package bom_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/bom"
)

// 根据开头字节查找历史名称和编解码器名称。
func ExampleDetect() {
	m := bom.Detect("\xef\xbb\xbf订单")
	fmt.Println(m.Name, m.Key)
	// Output: utf8 utf-8
}

// TestDetect 识别相同前缀中的最长完整标记，跳过不在开头的标记。
func TestDetect(t *testing.T) {
	for _, tc := range []struct{ header, name string }{
		{"", ""}, {"\xff", ""}, {"\xff\xfe", "utf16-le"}, {"\xff\xfe\x00", "utf16-le"}, {"\xff\xfe\x00\x00", "utf32-le"}, {"A\xef\xbb\xbf", ""},
	} {
		m := bom.Detect(tc.header)
		if m.Name != tc.name || m != bom.Detect([]byte(tc.header)) {
			t.Fatalf("%x 得到 %+v", tc.header, m)
		}
	}
}
