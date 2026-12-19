package ecore_test

import (
	"github.com/duolabmeng6/goefun/v2/ecore"
	"testing"
)

// E文本区分 将同一组过滤函数用于混排测试。go vet 按下划线拆解示例名，
// 测试包中也按相同的前缀和字段组织。示例始终调用 ecore 的原函数。
var E文本区分 = struct {
	只取字母, 只取数字, 只取汉子, 只取符号 func(string) string
}{
	只取字母: ecore.E文本区分_只取字母,
	只取数字: ecore.E文本区分_只取数字,
	只取汉子: ecore.E文本区分_只取汉子,
	只取符号: ecore.E文本区分_只取符号,
}

// TestMixedText 核对同一段文本中数字、字母、汉字与符号的筛选结果。
func TestMixedText(t *testing.T) {
	const text = "中文 Go-2026 + €!"
	for _, tc := range []struct {
		filter func(string) string
		want   string
	}{
		{E文本区分.只取字母, "Go"}, {E文本区分.只取数字, "2026"},
		{E文本区分.只取汉子, "中文"}, {E文本区分.只取符号, "+€"},
	} {
		if got := tc.filter(text); got != tc.want {
			t.Errorf("从 %q 筛出 %q，期望 %q", text, got, tc.want)
		}
	}
}
