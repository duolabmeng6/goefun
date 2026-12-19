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

// TestE文本取左边 验证找不到标记和重复出现标记时的左侧文本。
func TestE文本取左边(t *testing.T) {
	if got := text.E文本取左边("甲乙", "缺"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本取左边("a:b:c", ":"); got != "a" {
		t.Errorf("得到 %v，期望 %v", got, "a")
	}
}

// TestE文本取右边 验证找不到标记和重复出现标记时的右侧文本。
func TestE文本取右边(t *testing.T) {
	if got := text.E文本取右边("甲乙", "缺"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本取右边("a:b:c", ":"); got != "b:c" {
		t.Errorf("得到 %v，期望 %v", got, "b:c")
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

// TestE文本删左边 检查删除长度超限及混排文本的前缀。
func TestE文本删左边(t *testing.T) {
	if got := text.E文本删左边("甲乙", 3); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本删左边("甲Go", 1); got != "Go" {
		t.Errorf("得到 %v，期望 %v", got, "Go")
	}
}

// TestE文本删右边 检查删除长度超限及混排文本的后缀。
func TestE文本删右边(t *testing.T) {
	if got := text.E文本删右边("甲乙", 3); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本删右边("Go甲", 1); got != "Go" {
		t.Errorf("得到 %v，期望 %v", got, "Go")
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

// TestE文本取出文本中汉字 检查无汉字及夹杂表情的输入。
func TestE文本取出文本中汉字(t *testing.T) {
	if got := text.E文本取出文本中汉字("A-1"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本取出文本中汉字("甲🙂乙"); got != "甲乙" {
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

// TestE文本是否为小写字母 核对重音字母和没有小写字母的输入。
func TestE文本是否为小写字母(t *testing.T) {
	if got := text.E文本是否为小写字母("甲A2"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E文本是否为小写字母("Éé"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本是否为大写字母 核对重音字母和没有大写字母的输入。
func TestE文本是否为大写字母(t *testing.T) {
	if got := text.E文本是否为大写字母("甲a2"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E文本是否为大写字母("aÉ"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本是否为字母 区分汉字与有大小写属性的字母。
func TestE文本是否为字母(t *testing.T) {
	if got := text.E文本是否为字母("汉字"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E文本是否为字母("42ß"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本是否为数字 检查全角数字和完全没有数字的输入。
func TestE文本是否为数字(t *testing.T) {
	if got := text.E文本是否为数字("版本"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E文本是否为数字("A２"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本是否为汉字 检查纯英文和含有一个汉字的输入。
func TestE文本是否为汉字(t *testing.T) {
	if got := text.E文本是否为汉字("Go!"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E文本是否为汉字("2甲"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本区分_只取字母 验证保留带重音的字母并去掉数字和标点。
func TestE文本区分_只取字母(t *testing.T) {
	if got := text.E文本区分_只取字母("甲3"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本区分_只取字母("A-éb"); got != "Aéb" {
		t.Errorf("得到 %v，期望 %v", got, "Aéb")
	}
}

// TestE文本区分_只取数字 验证半角和全角数字都被保留。
func TestE文本区分_只取数字(t *testing.T) {
	if got := text.E文本区分_只取数字("甲"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本区分_只取数字("1A２"); got != "1２" {
		t.Errorf("得到 %v，期望 %v", got, "1２")
	}
}

// TestE文本区分_只取汉子 检查纯数字和夹有数字的中文。
func TestE文本区分_只取汉子(t *testing.T) {
	if got := text.E文本区分_只取汉子("123"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本区分_只取汉子("甲2乙"); got != "甲乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲乙")
	}
}

// TestE文本区分_只取符号 区分标点、货币符号和数学符号。
func TestE文本区分_只取符号(t *testing.T) {
	if got := text.E文本区分_只取符号("!?。"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本区分_只取符号("￥A+"); got != "￥+" {
		t.Errorf("得到 %v，期望 %v", got, "￥+")
	}
}

// TestE文本首字母改大写 确认空串和首项为汉字的文本保持不变。
func TestE文本首字母改大写(t *testing.T) {
	if got := text.E文本首字母改大写(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本首字母改大写("中文go"); got != "中文go" {
		t.Errorf("得到 %v，期望 %v", got, "中文go")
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

// TestE判断文本 核对没有关键字和数字关键字的情况。
func TestE判断文本(t *testing.T) {
	if got := text.E判断文本("甲"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E判断文本("A12", 12); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE判断文本s 检查未命中和数字关键字转文本。
func TestE判断文本s(t *testing.T) {
	if got := text.E判断文本s("甲", "乙"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E判断文本s("甲2", 2); got != "2" {
		t.Errorf("得到 %v，期望 %v", got, "2")
	}
}

// TestE判断文本前缀 检查空前缀和区分大小写的比较。
func TestE判断文本前缀(t *testing.T) {
	if got := text.E判断文本前缀("Go", "go"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E判断文本前缀("甲", ""); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE判断文本后缀 检查空后缀和区分大小写的比较。
func TestE判断文本后缀(t *testing.T) {
	if got := text.E判断文本后缀("A.GO", ".go"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if got := text.E判断文本后缀("甲", ""); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE文本单词首字母大写 验证只转换首词并兼容空输入。
func TestE文本单词首字母大写(t *testing.T) {
	if got := text.E文本单词首字母大写(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本单词首字母大写("go map"); got != "Go map" {
		t.Errorf("得到 %v，期望 %v", got, "Go map")
	}
}

// TestE文本句子首字母大写 检查空输入和多词标题转换。
func TestE文本句子首字母大写(t *testing.T) {
	if got := text.E文本句子首字母大写(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if got := text.E文本句子首字母大写("go map"); got != "Go Map" {
		t.Errorf("得到 %v，期望 %v", got, "Go Map")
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
