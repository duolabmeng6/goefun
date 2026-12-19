package text_test

import (
	"reflect"
	"regexp"
	"sort"
	"testing"

	"github.com/duolabmeng6/goefun/v3/text"
)

// TestE格式化文本 检查数字零按十进制格式输出。
func TestE格式化文本(t *testing.T) {
	if got := text.E格式化文本("%d", 0); got != "0" {
		t.Errorf("得到 %v，期望 %v", got, "0")
	}
}

// TestStrCut 核对省略右标记和使用过多分隔符的结果。
func TestStrCut(t *testing.T) {
	if got := text.StrCut("x=8", "="); got != "8" {
		t.Errorf("得到 %v，期望 %v", got, "8")
	}
	if got := text.StrCut("x", "a$b$c"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE文本取标记两侧 核对首个标记两侧的内容，区分标记缺失和标记为空。
func TestE文本取标记两侧(t *testing.T) {
	for _, tc := range []struct {
		in, mark, left, right string
	}{
		{"甲乙", "缺", "", ""},
		{"甲乙", "", "甲乙", "甲乙"},
		{"a:b:c", ":", "a", "b:c"},
		{"甲乙", "甲", "", "乙"},
		{"甲乙", "乙", "甲", ""},
	} {
		if got := text.E文本取左边(tc.in, tc.mark); got != tc.left {
			t.Errorf("取 %q 中 %q 左边得到 %q，期望 %q", tc.in, tc.mark, got, tc.left)
		}
		if got := text.E文本取右边(tc.in, tc.mark); got != tc.right {
			t.Errorf("取 %q 中 %q 右边得到 %q，期望 %q", tc.in, tc.mark, got, tc.right)
		}
	}
}

// TestE文本取出中间文本 区分省略右标记和找不到右标记。
func TestE文本取出中间文本(t *testing.T) {
	if got := text.E文本取出中间文本("前[正文", "[", "]"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本取出中间文本("前[正文", "[", ""); got != "正文" {
		t.Errorf("得到 %v，期望 %v", got, "正文")
	}
}

// TestE文本从两端删除 验证从左端或右端按码点删除，覆盖零长度、恰好删完和超限。
func TestE文本从两端删除(t *testing.T) {
	for _, tc := range []struct {
		in                  string
		n                   int64
		dropLeft, dropRight string
	}{
		{"甲乙", 0, "甲乙", "甲乙"},
		{"甲Go", 1, "Go", "甲G"},
		{"Go甲", 1, "o甲", "Go"},
		{"甲乙", 2, "", ""},
		{"甲乙", 3, "", ""},
	} {
		if got := text.E文本删左边(tc.in, tc.n); got != tc.dropLeft {
			t.Errorf("从 %q 左端删除 %d 个码点得到 %q，期望 %q", tc.in, tc.n, got, tc.dropLeft)
		}
		if got := text.E文本删右边(tc.in, tc.n); got != tc.dropRight {
			t.Errorf("从 %q 右端删除 %d 个码点得到 %q，期望 %q", tc.in, tc.n, got, tc.dropRight)
		}
	}
}

// TestE文本删中间 检查删除长度为零和超过剩余长度的情况。
func TestE文本删中间(t *testing.T) {
	if got := text.E文本删中间("甲Go", 1, 8); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := text.E文本删中间("甲乙", 1, 0); got != "甲乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲乙")
	}
}

// TestE文本逐字分割 检查空切片和中英文混排的拆分。
func TestE文本逐字分割(t *testing.T) {
	if got, want := text.E文本逐字分割(""), []string{}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got, want := text.E文本逐字分割("a甲"), []string{"a", "甲"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestE文本颠倒 确认反转时表情保留完整。
func TestE文本颠倒(t *testing.T) {
	if got := text.E文本颠倒(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本颠倒("甲🙂"); got != "🙂甲" {
		t.Errorf("得到 %v，期望 %v", got, "🙂甲")
	}
}

// TestE文本自动补零 验证不会截断长数字，负号占用一位宽度。
func TestE文本自动补零(t *testing.T) {
	if got := text.E文本自动补零("123", 2); got != "123" {
		t.Errorf("得到 %v，期望 %v", got, "123")
	}
	if got := text.E文本自动补零("-3", 3); got != "-03" {
		t.Errorf("得到 %v，期望 %v", got, "-03")
	}
}

// TestE文本字符分类与提取 核对同一段文本包含的字符类别和按原顺序保留的字符。
func TestE文本字符分类与提取(t *testing.T) {
	type 类别 struct {
		小写, 大写, 字母, 数字, 汉字 bool
	}
	type 字符 struct {
		字母, 数字, 汉字, 符号 string
	}
	for _, tc := range []struct {
		原文 string
		包含 类别
		提取 字符
	}{
		{"", 类别{}, 字符{}},
		{"甲A2", 类别{大写: true, 字母: true, 数字: true, 汉字: true}, 字符{字母: "A", 数字: "2", 汉字: "甲"}},
		{"甲a2", 类别{小写: true, 字母: true, 数字: true, 汉字: true}, 字符{字母: "a", 数字: "2", 汉字: "甲"}},
		{"Éé", 类别{小写: true, 大写: true, 字母: true}, 字符{字母: "Éé"}},
		{"aÉ", 类别{小写: true, 大写: true, 字母: true}, 字符{字母: "aÉ"}},
		{"A-éb", 类别{小写: true, 大写: true, 字母: true}, 字符{字母: "Aéb"}},
		{"Go!", 类别{小写: true, 大写: true, 字母: true}, 字符{字母: "Go"}},
		{"42ß", 类别{小写: true, 字母: true, 数字: true}, 字符{字母: "ß", 数字: "42"}},
		{"A-1", 类别{大写: true, 字母: true, 数字: true}, 字符{字母: "A", 数字: "1"}},
		{"A２", 类别{大写: true, 字母: true, 数字: true}, 字符{字母: "A", 数字: "２"}},
		{"1A２", 类别{大写: true, 字母: true, 数字: true}, 字符{字母: "A", 数字: "1２"}},
		{"123", 类别{数字: true}, 字符{数字: "123"}},
		{"½", 类别{数字: true}, 字符{数字: "½"}},
		{"甲", 类别{汉字: true}, 字符{汉字: "甲"}},
		{"汉字", 类别{汉字: true}, 字符{汉字: "汉字"}},
		{"版本", 类别{汉字: true}, 字符{汉字: "版本"}},
		{"2甲", 类别{数字: true, 汉字: true}, 字符{数字: "2", 汉字: "甲"}},
		{"甲3", 类别{数字: true, 汉字: true}, 字符{数字: "3", 汉字: "甲"}},
		{"甲2乙", 类别{数字: true, 汉字: true}, 字符{数字: "2", 汉字: "甲乙"}},
		{"甲🙂乙", 类别{汉字: true}, 字符{汉字: "甲乙", 符号: "🙂"}},
		{"!?。", 类别{}, 字符{}},
		{"￥A+", 类别{大写: true, 字母: true}, 字符{字母: "A", 符号: "￥+"}},
	} {
		s := tc.原文
		包含 := 类别{
			小写: text.E文本是否为小写字母(s),
			大写: text.E文本是否为大写字母(s),
			字母: text.E文本是否为字母(s),
			数字: text.E文本是否为数字(s),
			汉字: text.E文本是否为汉字(s),
		}
		if 包含 != tc.包含 {
			t.Errorf("判断 %q 得到 %+v，期望 %+v", s, 包含, tc.包含)
		}
		提取 := 字符{
			字母: text.E文本区分_只取字母(s),
			数字: text.E文本区分_只取数字(s),
			汉字: text.E文本区分_只取汉子(s),
			符号: text.E文本区分_只取符号(s),
		}
		if 提取 != tc.提取 {
			t.Errorf("筛选 %q 得到 %#v，期望 %#v", s, 提取, tc.提取)
		}
		if got := text.E文本取出文本中汉字(s); got != tc.提取.汉字 {
			t.Errorf("从 %q 取出汉字得到 %q，期望 %q", s, got, tc.提取.汉字)
		}
	}
}

// TestE取文本字数 验证组合字符按多个码点计算。
func TestE取文本字数(t *testing.T) {
	if got := text.E取文本字数(""); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
	if got := text.E取文本字数("a\u0301"); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
}

// TestE判断文本关键字 区分未传关键字和空关键字，按参数顺序返回首次命中项。
func TestE判断文本关键字(t *testing.T) {
	for _, tc := range []struct {
		in       string
		keywords []any
		found    bool
		first    string
	}{
		{"甲", nil, false, ""},
		{"甲", []any{""}, true, ""},
		{"甲", []any{"", "甲"}, true, ""},
		{"甲", []any{"乙"}, false, ""},
		{"A12", []any{12}, true, "12"},
		{"甲2", []any{2}, true, "2"},
		{"甲乙", []any{"丙", "乙", "甲"}, true, "乙"},
		{"甲乙", []any{"丙", "甲", "乙"}, true, "甲"},
	} {
		if got := text.E判断文本(tc.in, tc.keywords...); got != tc.found {
			t.Errorf("在 %q 中判断关键字 %#v 得到 %t，期望 %t", tc.in, tc.keywords, got, tc.found)
		}
		if got := text.E判断文本s(tc.in, tc.keywords...); got != tc.first {
			t.Errorf("在 %q 中查找关键字 %#v 首先命中 %q，期望 %q", tc.in, tc.keywords, got, tc.first)
		}
	}
}

// TestE判断文本前后缀 核对空串、大小写和只能在一端匹配的文本。
func TestE判断文本前后缀(t *testing.T) {
	for _, tc := range []struct {
		in, part       string
		prefix, suffix bool
	}{
		{"甲", "", true, true},
		{"Go", "go", false, false},
		{"A.GO", ".go", false, false},
		{"A.GO", "A", true, false},
		{"A.GO", ".GO", false, true},
	} {
		if got := text.E判断文本前缀(tc.in, tc.part); got != tc.prefix {
			t.Errorf("判断 %q 的前缀 %q 得到 %t，期望 %t", tc.in, tc.part, got, tc.prefix)
		}
		if got := text.E判断文本后缀(tc.in, tc.part); got != tc.suffix {
			t.Errorf("判断 %q 的后缀 %q 得到 %t，期望 %t", tc.in, tc.part, got, tc.suffix)
		}
	}
}

// TestE文本首字母大写 区分仅转换开头的 ASCII 字母和逐词转换 Unicode 首字母。
func TestE文本首字母大写(t *testing.T) {
	for _, tc := range []struct {
		in, first, title string
	}{
		{"", "", ""},
		{"中文go", "中文go", "中文go"},
		{"go map", "Go map", "Go Map"},
		{"école\tgo", "école\tgo", "École\tGo"},
	} {
		if got := text.E文本首字母改大写(tc.in); got != tc.first {
			t.Errorf("首字母改大写 %q 得到 %q，期望 %q", tc.in, got, tc.first)
		}
		if got := text.E文本单词首字母大写(tc.in); got != tc.first {
			t.Errorf("单词首字母大写 %q 得到 %q，期望 %q", tc.in, got, tc.first)
		}
		if got := text.E文本句子首字母大写(tc.in); got != tc.title {
			t.Errorf("句子首字母大写 %q 得到 %q，期望 %q", tc.in, got, tc.title)
		}
	}
}

// TestE文本自动换行 核对默认换行符和超过目标宽度的长词。
func TestE文本自动换行(t *testing.T) {
	if got := text.E文本自动换行("one two", 4, ""); got != "one\ntwo" {
		t.Errorf("得到 %v，期望 %v", got, "one\ntwo")
	}
	if got := text.E文本自动换行("verylong", 3, "-"); got != "verylong" {
		t.Errorf("得到 %v，期望 %v", got, "verylong")
	}
}

// TestE文本搜索切片文本 确认找不到时返回负值，重复时取首项。
func TestE文本搜索切片文本(t *testing.T) {
	if got := text.E文本搜索切片文本(nil, "x"); got != -1 {
		t.Errorf("得到 %v，期望 %v", got, -1)
	}
	if got := text.E文本搜索切片文本([]string{"x", "x"}, "x"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE文本取随机字母 验证生成长度和字符范围。
func TestE文本取随机字母(t *testing.T) {
	s := text.E文本取随机字母(32, 1)
	if !regexp.MustCompile("^[A-Z]{32}$").MatchString(s) {
		t.Fatalf("字符集或长度错误 %q", s)
	}
	if s := text.E文本取随机字母(16, 0); !regexp.MustCompile("^[a-z]{16}$").MatchString(s) {
		t.Fatalf("小写串 %q", s)
	}
}

// TestE文本取随机字母和数字 验证生成长度和字符范围。
func TestE文本取随机字母和数字(t *testing.T) {
	s := text.E文本取随机字母和数字(32)
	if !regexp.MustCompile("^[a-zA-Z0-9]{32}$").MatchString(s) {
		t.Fatalf("字符集或长度错误 %q", s)
	}
}

// TestE文本取随机数字 验证生成长度和字符范围。
func TestE文本取随机数字(t *testing.T) {
	s := text.E文本取随机数字(32)
	if !regexp.MustCompile("^[0-9]{32}$").MatchString(s) {
		t.Fatalf("字符集或长度错误 %q", s)
	}
}

// TestE文本取随机姓氏 核对姓氏为单个汉字。
func TestE文本取随机姓氏(t *testing.T) {
	if s := text.E文本取随机姓氏(); !regexp.MustCompile("^\\p{Han}$").MatchString(s) {
		t.Fatalf("姓氏 %q", s)
	}
}

// TestE文本相似文本 验证多字节文本和可省略的百分比输出。
func TestE文本相似文本(t *testing.T) {
	var p float64
	if n := text.E文本相似文本("甲", "甲", &p); n != 3 || p != 100 {
		t.Fatalf("字节数 %d，百分比 %v", n, p)
	}
	if n := text.E文本相似文本("", "", nil); n != 0 {
		t.Fatalf("空串匹配了 %d 字节", n)
	}
}

// TestE文本随机文本 验证打乱后重复码点及其数量保持不变。
func TestE文本随机文本(t *testing.T) {
	r := []rune(text.E文本随机文本("甲a甲"))
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	if string(r) != "a甲甲" {
		t.Fatalf("字符集合改变 %q", string(r))
	}
}

// TestReplacementBounds 核对替换使用的下标、次数及越界保护。
func TestReplacementBounds(t *testing.T) {
	for _, start := range []int{-1, 2, 3} {
		if got := text.E文本替换("甲乙", start, 1, "丙"); got != "甲乙" {
			t.Errorf("偏移 %d 越界时得到 %q", start, got)
		}
	}
	if got := text.E子文本替换("甲aA", "a", "b", 5, 1, false); got != "甲ab" {
		t.Fatalf("按字节位置忽略大小写替换得到 %q", got)
	}
	if got := text.E子文本替换("aa", "a", "b", 1, 0, true); got != "aa" {
		t.Fatalf("零次替换得到 %q", got)
	}
}

// TestVariableLengthReplace 检查长度变化、空查找串、越界和 Unicode 折叠后仍按原文定位。
func TestVariableLengthReplace(t *testing.T) {
	for _, tc := range []struct {
		in, old, repl string
		start, n      int
		match         bool
		want          string
	}{
		{"北京-北京", "北京", "B", 1, -1, true, "B-B"},
		{"XXx", "x", "北京", 1, 2, false, "北京北京x"},
		{"Go", "", "+ ", 1, -1, true, "Go"},
		{"Go", "Go", "g", 3, -1, true, "Go"},
		{"中：KKk", "k", "$", 5, -1, false, "中：$$$"},
		{"aaa", "a", "", 1, -1, false, ""},
	} {
		if got := text.E子文本替换(tc.in, tc.old, tc.repl, tc.start, tc.n, tc.match); got != tc.want {
			t.Errorf("替换 %q 得到 %q，期望 %q", tc.in, got, tc.want)
		}
	}
	if got := text.E文本替换("abcd", 0, 2, "甲"); got != "abcd" {
		t.Fatalf("替换长度不足时得到 %q", got)
	}
	if n := text.E文本相似文本("x马y山z", "x马a山z", nil); n != 8 {
		t.Fatalf("左右分段共同字节数 %d", n)
	}
	if text.E文本取随机字母(2, 9) != "" || text.E文本取随机数字(-1) != "" {
		t.Fatal("无效字符集或长度应为空串")
	}
}
