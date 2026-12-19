package core_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v3/core"
	"github.com/duolabmeng6/goefun/v3/text"
)

// TestTextCompatibility 比较 core 与 text 的文本位置和截取行为。
func TestTextCompatibility(t *testing.T) {
	for _, s := range []string{"", "甲Go乙Go", "🙂ab", "go"} {
		n := core.E取文本长度(s)
		if n != text.E取文本长度(s) {
			t.Fatalf("长度不一致 %q", s)
		}
		for i := int64(0); i <= n; i++ {
			if core.E取文本左边(s, i) != text.E取文本左边(s, i) ||
				core.E取文本右边(s, i) != text.E取文本右边(s, i) ||
				core.E取文本中间(s, i, n-i) != text.E取文本中间(s, i, n-i) ||
				core.E寻找文本(s, "go", int(i), true) != text.E寻找文本(s, "go", int(i), true) ||
				core.E倒找文本(s, "Go", int(i), false) != text.E倒找文本(s, "Go", int(i), false) {
				t.Fatalf("接口不一致 %q 位置 %d", s, i)
			}
		}
	}
}
