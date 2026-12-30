package text_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/text"
)

// TestSlice 验证混排文本、组合字符、无效编码和超大偏移下的截取结果。
func TestSlice(t *testing.T) {
	for _, tc := range []struct {
		s                   string
		length, start, n    int64
		left, right, middle string
	}{
		{"", 0, 0, 1, "", "", ""},
		{"甲Go乙", 4, 1, 2, "甲G", "o乙", "Go"},
		{"a\u0301🙂", 3, 2, 1, "a", "🙂", "🙂"},
		{"甲乙", 2, -1, 1, "甲", "乙", "甲"},
		{"甲乙", 2, 2, 0, "", "", ""},
		{"甲乙", 2, 0, -1, "", "", ""},
		{"甲乙", 2, 1, math.MaxInt64, "甲乙", "甲乙", "乙"},
		{"甲乙", 2, math.MaxInt64, 1, "甲", "乙", ""},
		{"\xff", 1, 0, 1, "�", "�", "�"},
	} {
		if n := text.E取文本长度(tc.s); n != tc.length {
			t.Errorf("%q 长度 %d，期望 %d", tc.s, n, tc.length)
		}
		got := [3]string{text.E取文本左边(tc.s, tc.n), text.E取文本右边(tc.s, tc.n), text.E取文本中间(tc.s, tc.start, tc.n)}
		testcheck.Checkf(t, got == [3]string{tc.left, tc.right, tc.middle}, "%+v 实际 %q", tc, got)
	}
}

// TestSearch 验证正向位置与倒向偏移的差异、空串、重复匹配及大小写。
func TestSearch(t *testing.T) {
	for _, tc := range []struct {
		s, sub      string
		start       int
		fold        bool
		first, last int
	}{
		{"甲Go乙Go", "Go", 0, false, 2, 4},
		{"甲Go乙Go", "Go", 3, false, 5, 1},
		{"甲Go乙Go", "go", 2, true, 2, -1},
		{"甲Go乙Go", "go", -1, false, -1, -1},
		{"甲甲甲", "甲甲", 0, false, 1, 1},
		{"Ä乙", "ä", 0, true, 1, 0},
		{"甲", "甲", math.MaxInt, false, -1, 0},
		{"甲", "", 2, false, 2, 1},
		{"", "", 0, false, 1, 0},
		{"", "乙", 0, false, -1, -1},
	} {
		f := text.E寻找文本(tc.s, tc.sub, tc.start, tc.fold)
		l := text.E倒找文本(tc.s, tc.sub, tc.start, tc.fold)
		testcheck.Checkf(t, f == tc.first && l == tc.last, "%+v 实际正向 %d 倒向 %d", tc, f, l)
	}
}

// 用正向查找结果截取原文，并单独处理没有命中的情况。
func Example() {
	for _, s := range []string{"欢迎使用Go语言", "没有匹配"} {
		pos := text.E寻找文本(s, "Go", 1, false)
		if pos == -1 {
			fmt.Println("未找到")
			continue
		}
		fmt.Println(text.E取文本中间(s, int64(pos-1), 2))
	}
	// Output:
	// Go
	// 未找到
}
