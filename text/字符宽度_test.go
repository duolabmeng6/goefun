package text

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

// Test映射双向一致 检查连续映射的每个正逆向条目和重复值。
func Test映射双向一致(t *testing.T) {
	n := 0
	seen := map[rune]bool{}
	for _, row := range 宽度对应 {
		c := row.半角起点
		for _, v := range row.全角字符 {
			if toSBC(c) != v || toDBC(v) != c || !isSBC(c) || seen[v] {
				t.Fatalf("映射冲突 %U 与 %U", c, v)
			}
			seen[v] = true
			n++
			c++
		}
	}
	if n != 131 {
		t.Fatalf("特殊字符映射有 %d 对", n)
	}
}
