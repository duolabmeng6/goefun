package core

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestE取文本长度 核对空串和中英文混排的码点数。
func TestE取文本长度(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"", 0},
		{"Hello, 世界！", 10},
		{"Go语言", 4},
	} {
		if got := E取文本长度(tc.input); got != tc.want {
			t.Errorf("E取文本长度(%q) = %d，期望 %d", tc.input, got, tc.want)
		}
	}
}

// Test取文本左右两边 按相同的码点数截取前缀和后缀，超过长度时两端都返回全文。
func Test取文本左右两边(t *testing.T) {
	for _, tc := range []struct {
		input       string
		n           int64
		left, right string
	}{
		{"Hello, 世界！", 7, "Hello, ", "lo, 世界！"},
		{"Go语言", 3, "Go语", "o语言"},
		{"Go语言", 10, "Go语言", "Go语言"},
		{"甲🙂乙", 2, "甲🙂", "🙂乙"},
	} {
		if got := E取文本左边(tc.input, tc.n); got != tc.left {
			t.Errorf("E取文本左边(%q, %d) = %q，期望 %q", tc.input, tc.n, got, tc.left)
		}
		if got := E取文本右边(tc.input, tc.n); got != tc.right {
			t.Errorf("E取文本右边(%q, %d) = %q，期望 %q", tc.input, tc.n, got, tc.right)
		}
	}
}

// TestE取文本中间 核对从零起算的码点偏移和截取长度。
func TestE取文本中间(t *testing.T) {
	for _, tc := range []struct {
		input    string
		start, n int64
		want     string
	}{
		{"Hello, 世界！", 7, 3, "世界！"},
		{"Go语言", 2, 2, "语言"},
		{"Go语言", 10, 10, ""},
		{"甲🙂乙", 1, 1, "🙂"},
	} {
		if got := E取文本中间(tc.input, tc.start, tc.n); got != tc.want {
			t.Errorf("E取文本中间(%q, %d, %d) = %q，期望 %q", tc.input, tc.start, tc.n, got, tc.want)
		}
	}
}

// TestE字符 从给定字符码还原对应字符。
func TestE字符(t *testing.T) {
	tests := []struct {
		输入   int8
		期望输出 string
	}{
		{65, "A"},
		{97, "a"},
		{33, "!"},
	}

	for _, tt := range tests {
		if 输出 := E字符(tt.输入); 输出 != tt.期望输出 {
			t.Errorf("E字符(%v) = %v，期望输出 %v", tt.输入, 输出, tt.期望输出)
		}
	}
}

// TestE取代码 比较首个字符的码点值。
func TestE取代码(t *testing.T) {
	tests := []struct {
		欲取字符代码的文本 string
		期望输出      int
	}{
		{"Hello, 世界", 72},
		{"中文", 20013},
		{"", 0},
	}

	for _, tt := range tests {
		if 输出 := E取代码(tt.欲取字符代码的文本); 输出 != tt.期望输出 {
			t.Errorf("E取代码(%v) = %v，期望输出 %v", tt.欲取字符代码的文本, 输出, tt.期望输出)
		}
	}
}

// Test文本查找位置 正向从指定位置查找并返回从 1 起算的位置，倒向在指定长度内查找并返回从 0 起算的偏移。
func Test文本查找位置(t *testing.T) {
	for _, tc := range []struct {
		input, sub   string
		fold         bool
		start, limit int
		first, last  int
	}{
		{"hello world", "lo", false, 0, 0, 4, 3},
		{"GoLang编程", "lang", true, 0, 7, 3, 2},
		{"GoLang编程", "lang", false, 0, 7, -1, -1},
		{"", "test", false, 0, 0, -1, -1},
		{"甲🙂甲", "甲", false, 1, 0, 1, 2},
		{"甲🙂甲", "甲", false, 2, 2, 3, 0},
		{"甲🙂甲", "", false, 4, 0, 4, 3},
	} {
		if got := E寻找文本(tc.input, tc.sub, tc.start, tc.fold); got != tc.first {
			t.Errorf("E寻找文本(%q, %q, %d, %t) = %d，期望 %d", tc.input, tc.sub, tc.start, tc.fold, got, tc.first)
		}
		if got := E倒找文本(tc.input, tc.sub, tc.limit, tc.fold); got != tc.last {
			t.Errorf("E倒找文本(%q, %q, %d, %t) = %d，期望 %d", tc.input, tc.sub, tc.limit, tc.fold, got, tc.last)
		}
	}
}

// Test文本大小写 核对英文字母和带重音字母的大小写转换，汉字保持不变。
func Test文本大小写(t *testing.T) {
	for _, tc := range []struct {
		lower, upper string
	}{
		{"hello", "HELLO"},
		{"甲é", "甲É"},
	} {
		if got := E到大写(tc.lower); got != tc.upper {
			t.Errorf("E到大写(%q) = %q，期望 %q", tc.lower, got, tc.upper)
		}
		if got := E到小写(tc.upper); got != tc.lower {
			t.Errorf("E到小写(%q) = %q，期望 %q", tc.upper, got, tc.lower)
		}
	}
}

// Test文本全半角 核对字母、数字、标点和空格的宽度转换。
func Test文本全半角(t *testing.T) {
	for _, tc := range []struct {
		half, full string
	}{
		{"hello", "ｈｅｌｌｏ"},
		{"甲 A1!", "甲　Ａ１！"},
	} {
		if got := E到全角(tc.half); got != tc.full {
			t.Errorf("E到全角(%q) = %q，期望 %q", tc.half, got, tc.full)
		}
		if got := E到半角(tc.full); got != tc.half {
			t.Errorf("E到半角(%q) = %q，期望 %q", tc.full, got, tc.half)
		}
	}
}

// Test文本删空白 区分只删一端半角空格、删除两端空白和删除全部空白。
func Test文本删空白(t *testing.T) {
	const mixed = "  \t甲 乙\u3000  "
	for _, tc := range []struct {
		name        string
		trim        func(string) string
		input, want string
	}{
		{"E删首空", E删首空, "  这是一段带有首部空格的文本。", "这是一段带有首部空格的文本。"},
		{"E删尾空", E删尾空, "这是一段带有尾部空格的文本。  ", "这是一段带有尾部空格的文本。"},
		{"E删首尾空", E删首尾空, "  这是一段带有首尾空格的文本。  ", "这是一段带有首尾空格的文本。"},
		{"E删全部空", E删全部空, "  这 是 一 段 带 有 空 格 的 文 本 。  ", "这是一段带有空格的文本。"},
		{"E删首空", E删首空, mixed, "\t甲 乙\u3000  "},
		{"E删尾空", E删尾空, mixed, "  \t甲 乙\u3000"},
		{"E删首尾空", E删首尾空, mixed, "甲 乙"},
		{"E删全部空", E删全部空, mixed, "甲乙"},
	} {
		if got := tc.trim(tc.input); got != tc.want {
			t.Errorf("%s(%q) = %q，期望 %q", tc.name, tc.input, got, tc.want)
		}
	}
}

// TestE文本替换 在指定的码点范围内覆盖两个汉字。
func TestE文本替换(t *testing.T) {
	input := "这是一个测试文本，用来进行文本替换的测试。"
	expected := "这是一个测试替换，用来进行文本替换的测试。"

	result := E文本替换(input, 6, 2, "替换")

	testcheck.Checkf(t, result == expected, "E文本替换 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
}

// TestE子文本替换 验证负次数会替换所有匹配的等长子串。
func TestE子文本替换(t *testing.T) {
	input := "这是一个测试文本，用来进行文本替换的测试。替换替换"
	expected := "这是一个测试文本，用来进行文本修改的测试。修改修改"

	result := E子文本替换(input, "替换", "修改", 0, -1, false)

	testcheck.Checkf(t, result == expected, "E子文本替换 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
}

// TestE取空白文本 确认返回指定数量的半角空格。
func TestE取空白文本(t *testing.T) {
	expected := "     "

	result := E取空白文本(5)

	testcheck.Checkf(t, result == expected, "E取空白文本 测试失败，期望输出：%s，实际输出：%s", expected, result)
}

// TestE取重复文本 核对同一段中文重复三次的结果。
func TestE取重复文本(t *testing.T) {
	input := "测试"
	expected := "测试测试测试"

	result := E取重复文本(3, input)

	testcheck.Checkf(t, result == expected, "E取重复文本 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
}

// TestE分割文本 检查按逗号拆分后的元素及顺序。
func TestE分割文本(t *testing.T) {
	input := "这,是,一个,用,逗号分割,的文本。"
	expected := []string{"这", "是", "一个", "用", "逗号分割", "的文本。"}

	result := E分割文本(input, ",")

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("E分割文本 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}
