package ecore_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
	"github.com/duolabmeng6/goefun/v2/etext"
)

// TestTextCompatibility 比较 ecore 与 etext 的文本位置和截取行为。
func TestTextCompatibility(t *testing.T) {
	for _, s := range []string{"", "甲Go乙Go", "🙂ab", "go"} {
		n := ecore.E取文本长度(s)
		if n != etext.E取文本长度(s) {
			t.Fatalf("长度不一致 %q", s)
		}
		for i := int64(0); i <= n; i++ {
			if ecore.E取文本左边(s, i) != etext.E取文本左边(s, i) ||
				ecore.E取文本右边(s, i) != etext.E取文本右边(s, i) ||
				ecore.E取文本中间(s, i, n-i) != etext.E取文本中间(s, i, n-i) ||
				ecore.E寻找文本(s, "go", int(i), true) != etext.E寻找文本(s, "go", int(i), true) ||
				ecore.E倒找文本(s, "Go", int(i), false) != etext.E倒找文本(s, "Go", int(i), false) {
				t.Fatalf("接口不一致 %q 位置 %d", s, i)
			}
		}
	}
}
