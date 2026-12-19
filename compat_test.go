package goefun_test

import (
	"testing"

	. "github.com/duolabmeng6/goefun/v2/ecore"
)

// TestLegacyText 核对点导入时的函数签名和文本结果。
func TestLegacyText(t *testing.T) {
	const s = "甲Go乙Go"
	if E取文本长度(s) != 6 || E取文本左边(s, 2) != "甲G" || E取文本右边(s, 3) != "乙Go" {
		t.Fatal("中文与 ASCII 混排截取错误")
	}
	pos := E寻找文本(s, "go", 1, true)
	if pos != 2 || E取文本中间(s, int64(pos-1), 2) != "Go" || E倒找文本(s, "Go", 0, false) != 4 {
		t.Fatal("查找和截取的位置约定改变")
	}
	if E寻找文本(s, "go", 1, false) != -1 || E倒找文本(s, "无", 0, false) != -1 {
		t.Fatal("未找到应返回 -1")
	}
}
