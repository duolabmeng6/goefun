package ecore

import (
	"reflect"
	"testing"
)

// TestE取文本长度 核对空串和中英文混排的码点数。
func TestE取文本长度(t *testing.T) {
	cases := []struct {
		input    string
		expected int64
	}{
		{
			input:    "",
			expected: 0,
		},
		{
			input:    "Hello, 世界！",
			expected: 10,
		},
		{
			input:    "Go语言",
			expected: 4,
		},
	}

	for _, c := range cases {
		actual := E取文本长度(c.input)
		if actual != c.expected {
			t.Errorf("E取文本长度(%q) == %d, expected %d", c.input, actual, c.expected)
		}
	}
}

// TestE取文本左边 按码点比较取出的前缀。
func TestE取文本左边(t *testing.T) {
	cases := []struct {
		输入文本   string
		欲取出字符数 int64
		预期结果   string
	}{
		{
			输入文本:   "Hello, 世界！",
			欲取出字符数: 7,
			预期结果:   "Hello, ",
		},
		{
			输入文本:   "Go语言",
			欲取出字符数: 3,
			预期结果:   "Go语",
		},
		{
			输入文本:   "Go语言",
			欲取出字符数: 10,
			预期结果:   "Go语言",
		},
	}

	for _, c := range cases {
		实际结果 := E取文本左边(c.输入文本, c.欲取出字符数)
		if 实际结果 != c.预期结果 {
			t.Errorf("E取文本左边(%q, %d) == %q, 预期结果 %q", c.输入文本, c.欲取出字符数, 实际结果, c.预期结果)
		}
	}
}

// TestE取文本右边 检查从文本末尾取出的后缀。
func TestE取文本右边(t *testing.T) {
	cases := []struct {
		输入文本   string
		欲取出字符数 int64
		预期结果   string
	}{
		{
			输入文本:   "Hello, 世界！",
			欲取出字符数: 7,
			预期结果:   "lo, 世界！",
		},
		{
			输入文本:   "Go语言",
			欲取出字符数: 3,
			预期结果:   "o语言",
		},
		{
			输入文本:   "Go语言",
			欲取出字符数: 10,
			预期结果:   "Go语言",
		},
	}

	for _, c := range cases {
		实际结果 := E取文本右边(c.输入文本, c.欲取出字符数)
		if 实际结果 != c.预期结果 {
			t.Errorf("E取文本右边(%q, %d) == %q, 预期结果 %q", c.输入文本, c.欲取出字符数, 实际结果, c.预期结果)
		}
	}
}

// TestE取文本中间 核对起始偏移和截取长度。
func TestE取文本中间(t *testing.T) {
	cases := []struct {
		输入文本   string
		起始位置   int64
		欲取出字符数 int64
		预期结果   string
	}{
		{
			输入文本:   "Hello, 世界！",
			起始位置:   7,
			欲取出字符数: 3,
			预期结果:   "世界！",
		},
		{
			输入文本:   "Go语言",
			起始位置:   2,
			欲取出字符数: 2,
			预期结果:   "语言",
		},
		{
			输入文本:   "Go语言",
			起始位置:   10,
			欲取出字符数: 10,
			预期结果:   "",
		},
	}

	for _, c := range cases {
		实际结果 := E取文本中间(c.输入文本, c.起始位置, c.欲取出字符数)
		if 实际结果 != c.预期结果 {
			t.Errorf("E取文本中间(%q, %d, %d) == %q, 预期结果 %q", c.输入文本, c.起始位置, c.欲取出字符数, 实际结果, c.预期结果)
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

// TestE寻找文本 检查正向查找的起点和结果。
func TestE寻找文本(t *testing.T) {
	tests := []struct {
		被搜寻的文本   string
		欲寻找的文本   string
		起始搜寻位置   int
		是否不区分大小写 bool
		期望结果     int
	}{
		{
			被搜寻的文本:   "hello world",
			欲寻找的文本:   "lo",
			起始搜寻位置:   0,
			是否不区分大小写: false,
			期望结果:     4,
		},
		{
			被搜寻的文本:   "GoLang编程",
			欲寻找的文本:   "lang",
			起始搜寻位置:   0,
			是否不区分大小写: true,
			期望结果:     3,
		},
		{
			被搜寻的文本:   "",
			欲寻找的文本:   "test",
			起始搜寻位置:   0,
			是否不区分大小写: false,
			期望结果:     -1,
		},
	}

	for _, test := range tests {
		if E寻找文本(test.被搜寻的文本, test.欲寻找的文本, test.起始搜寻位置, test.是否不区分大小写) != test.期望结果 {
			t.Errorf("E寻找文本(%v, %v, %v, %v) 结果错误, 期望结果为 %v", test.被搜寻的文本, test.欲寻找的文本, test.起始搜寻位置, test.是否不区分大小写, test.期望结果)
		}
	}
}

// TestE倒找文本 检查倒序查找的搜索范围和偏移。
func TestE倒找文本(t *testing.T) {
	tests := []struct {
		被搜寻的文本   string
		欲寻找的文本   string
		起始搜寻位置   int
		是否不区分大小写 bool
		期望结果     int
	}{
		{
			被搜寻的文本:   "hello world",
			欲寻找的文本:   "lo",
			起始搜寻位置:   0,
			是否不区分大小写: false,
			期望结果:     3,
		},
		{
			被搜寻的文本:   "GoLang编程",
			欲寻找的文本:   "lang",
			起始搜寻位置:   7,
			是否不区分大小写: true,
			期望结果:     2,
		},
		{
			被搜寻的文本:   "",
			欲寻找的文本:   "test",
			起始搜寻位置:   0,
			是否不区分大小写: false,
			期望结果:     -1,
		},
	}

	for _, test := range tests {
		if E倒找文本(test.被搜寻的文本, test.欲寻找的文本, test.起始搜寻位置, test.是否不区分大小写) != test.期望结果 {
			t.Errorf("E倒找文本(%v, %v, %v, %v) 结果错误, 期望结果为 %v", test.被搜寻的文本, test.欲寻找的文本, test.起始搜寻位置, test.是否不区分大小写, test.期望结果)
		}
	}
}

// TestE到大写 核对英文字母转换为大写后的内容。
func TestE到大写(t *testing.T) {
	输入 := "hello"
	预期 := "HELLO"
	实际 := E到大写(输入)
	if 实际 != 预期 {
		t.Errorf("对输入%s,预期%s,获得%s", 输入, 预期, 实际)
	}
}

// TestE到小写 核对英文字母转换为小写后的内容。
func TestE到小写(t *testing.T) {
	输入 := "HELLO"
	预期 := "hello"
	实际 := E到小写(输入)
	if 实际 != 预期 {
		t.Errorf("对输入%s,预期%s,获得%s", 输入, 预期, 实际)
	}
}

// TestE到全角 检查字母的全角形式。
func TestE到全角(t *testing.T) {
	输入 := "hello"
	预期 := "ｈｅｌｌｏ"
	实际 := E到全角(输入)
	if 实际 != 预期 {
		t.Errorf("对输入%s,预期%s,获得%s", 输入, 预期, 实际)
	}
}

// TestE到半角 检查全角文本还原为半角后的内容。
func TestE到半角(t *testing.T) {
	输入 := "ｈｅｌｌｏ"
	预期 := "hello"
	实际 := E到半角(输入)
	if 实际 != 预期 {
		t.Errorf("对输入%s,预期%s,获得%s", 输入, 预期, 实际)
	}
}

// TestE删首空 验证开头空格被清除。
func TestE删首空(t *testing.T) {
	input := "  这是一段带有首部空格的文本。"
	expected := "这是一段带有首部空格的文本。"

	result := E删首空(input)

	if result != expected {
		t.Errorf("E删首空 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE删尾空 验证末尾空格被清除。
func TestE删尾空(t *testing.T) {
	input := "这是一段带有尾部空格的文本。  "
	expected := "这是一段带有尾部空格的文本。"

	result := E删尾空(input)

	if result != expected {
		t.Errorf("E删尾空 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE删首尾空 检查两端空格都被清除。
func TestE删首尾空(t *testing.T) {
	input := "  这是一段带有首尾空格的文本。  "
	expected := "这是一段带有首尾空格的文本。"

	result := E删首尾空(input)

	if result != expected {
		t.Errorf("E删首尾空 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE删全部空 核对去掉内部和两端空格后的内容。
func TestE删全部空(t *testing.T) {
	input := "  这 是 一 段 带 有 空 格 的 文 本 。  "
	expected := "这是一段带有空格的文本。"

	result := E删全部空(input)

	if result != expected {
		t.Errorf("E删全部空 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE文本替换 在指定的码点范围内覆盖两个汉字。
func TestE文本替换(t *testing.T) {
	input := "这是一个测试文本，用来进行文本替换的测试。"
	expected := "这是一个测试替换，用来进行文本替换的测试。"

	result := E文本替换(input, 6, 2, "替换")

	if result != expected {
		t.Errorf("E文本替换 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE子文本替换 验证负次数会替换所有匹配的等长子串。
func TestE子文本替换(t *testing.T) {
	input := "这是一个测试文本，用来进行文本替换的测试。替换替换"
	expected := "这是一个测试文本，用来进行文本修改的测试。修改修改"

	result := E子文本替换(input, "替换", "修改", 0, -1, false)

	if result != expected {
		t.Errorf("E子文本替换 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
}

// TestE取空白文本 确认返回指定数量的半角空格。
func TestE取空白文本(t *testing.T) {
	expected := "     "

	result := E取空白文本(5)

	if result != expected {
		t.Errorf("E取空白文本 测试失败，期望输出：%s，实际输出：%s", expected, result)
	}
}

// TestE取重复文本 核对同一段中文重复三次的结果。
func TestE取重复文本(t *testing.T) {
	input := "测试"
	expected := "测试测试测试"

	result := E取重复文本(3, input)

	if result != expected {
		t.Errorf("E取重复文本 测试失败，输入：%s，期望输出：%s，实际输出：%s", input, expected, result)
	}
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
