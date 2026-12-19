package ecore

import (
	"testing"
)

// TestWidthTables 核对半角识别、映射表和两种空格的差异。
func TestWidthTables(t *testing.T) {
	if !isSBC('A') || isSBC('甲') {
		t.Error("半角判定与预期不符")
	}
	for _, pair := range [][2]rune{
		{'A', 'Ａ'}, {'1', '１'}, {'ｱ', 'ア'}, {'甲', '甲'}, {' ', '　'}, {'\n', '\n'},
		{'¢', '￠'}, {'₩', '￦'}, {'⦅', '｟'}, {'⦆', '｠'}, {'￨', '│'}, {'￭', '■'}, {'￮', '○'},
		{'￩', '←'}, {'ﾡ', 'ㄱ'}, {'😀', '😀'}, {'©', '©'}, {'☆', '☆'}, {'あ', 'あ'}, {'ㄅ', 'ㄅ'},
	} {
		if got := toSBC(pair[0]); got != pair[1] {
			t.Errorf("%U 的全角为 %U，期望 %U", pair[0], got, pair[1])
		}
		if got := toDBC(pair[1]); got != pair[0] {
			t.Errorf("%U 的半角为 %U，期望 %U", pair[1], got, pair[0])
		}
	}
	if toASCIIDBC('！') != '!' || toASCIIDBC('　') != '　' {
		t.Error("ASCII 转换应保留全角空格")
	}
}
