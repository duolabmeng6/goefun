package ecore_test

import (
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// 统计带有表情符号的文本长度。
func ExampleE取文本长度() {
	fmt.Println(ecore.E取文本长度("Go语言🙂"))
	// Output:
	// 5
}

// 提取地区前缀。
func ExampleE取文本左边() {
	fmt.Println(ecore.E取文本左边("华东-2026", 2))
	// Output:
	// 华东
}

// 取订单号的后四位。
func ExampleE取文本右边() {
	fmt.Println(ecore.E取文本右边("订单A1234", 4))
	// Output:
	// 1234
}

// 跳过首个汉字，截取两个码点。
func ExampleE取文本中间() {
	fmt.Println(ecore.E取文本中间("学Go语言", 1, 2))
	// Output:
	// Go
}

// 把十进制字符码转换成字母。
func ExampleE字符() {
	fmt.Println(ecore.E字符(65))
	// Output:
	// A
}

// 读取首个汉字的码点。
func ExampleE取代码() {
	fmt.Println(ecore.E取代码("中文"))
	// Output:
	// 20013
}

// 忽略大小写进行正向查找。
func ExampleE寻找文本() {
	fmt.Println(ecore.E寻找文本("学Go写Go", "go", 1, true))
	// Output:
	// 2
}

// 查找最后一个分隔符，从 0 计数。
func ExampleE倒找文本() {
	fmt.Println(ecore.E倒找文本("文档/入门/示例", "/", 0, false))
	// Output:
	// 5
}

// 将英文部分改为大写。
func ExampleE到大写() {
	fmt.Println(ecore.E到大写("Go语言"))
	// Output:
	// GO语言
}

// 把域名转成小写。
func ExampleE到小写() {
	fmt.Println(ecore.E到小写("Go.Example"))
	// Output:
	// go.example
}

// 将 ASCII 字母和数字排成全角。
func ExampleE到全角() {
	fmt.Println(ecore.E到全角("Go 2"))
	// Output:
	// Ｇｏ　２
}

// 统一全角数字和字母。
func ExampleE到半角() {
	fmt.Println(ecore.E到半角("Ｇｏ　２"))
	// Output:
	// Go 2
}

// 去掉缩进用的半角空格。
func ExampleE删首空() {
	fmt.Println(ecore.E删首空("  正文"))
	// Output:
	// 正文
}

// 去掉行尾的半角空格。
func ExampleE删尾空() {
	fmt.Println(ecore.E删尾空("正文  "))
	// Output:
	// 正文
}

// 只清除名称两端的空白。
func ExampleE删首尾空() {
	fmt.Println(ecore.E删首尾空("\tGo 语言\n"))
	// Output:
	// Go 语言
}

// 删除编号中的空格和制表符。
func ExampleE删全部空() {
	fmt.Println(ecore.E删全部空("A 20\t26"))
	// Output:
	// A2026
}

// 在固定的码点范围内覆盖两个字。
func ExampleE文本替换() {
	fmt.Println(ecore.E文本替换("今天晴天", 2, 2, "多云"))
	// Output:
	// 今天多云
}

// 替换两处等长的子串。
func ExampleE子文本替换() {
	fmt.Println(ecore.E子文本替换("Go 和 Go", "Go", "GO", 1, -1, true))
	// Output:
	// GO 和 GO
}

// 检查生成的半角空格数。
func ExampleE取空白文本() {
	fmt.Println(len(ecore.E取空白文本(3)))
	// Output:
	// 3
}

// 重复一个短语三次。
func ExampleE取重复文本() {
	fmt.Println(ecore.E取重复文本(3, "加油"))
	// Output:
	// 加油加油加油
}

// 按中文逗号分割。
func ExampleE分割文本() {
	fmt.Println(ecore.E分割文本("春，夏，秋", "，"))
	// Output:
	// [春 夏 秋]
}

// 把订单序号补到三位。
func ExampleE格式化文本() {
	fmt.Println(ecore.E格式化文本("%s-%03d", "甲", 7))
	// Output:
	// 甲-007
}

// 用美元符号分开左右标记。
func ExampleStrCut() {
	fmt.Println(ecore.StrCut("编号[42]", "[$]"))
	// Output:
	// 42
}

// 取邮箱地址中位于分隔符左侧的部分。
func ExampleE文本取左边() {
	fmt.Println(ecore.E文本取左边("li@example.com", "@"))
	// Output:
	// li
}

// 取域名部分。
func ExampleE文本取右边() {
	fmt.Println(ecore.E文本取右边("li@example.com", "@"))
	// Output:
	// example.com
}

// 从通知中提取取件码。
func ExampleE文本取出中间文本() {
	fmt.Println(ecore.E文本取出中间文本("取件码【0421】", "【", "】"))
	// Output:
	// 0421
}

// 去掉两个码点的前缀。
func ExampleE文本删左边() {
	fmt.Println(ecore.E文本删左边("编号123", 2))
	// Output:
	// 123
}

// 去掉末尾的单位。
func ExampleE文本删右边() {
	fmt.Println(ecore.E文本删右边("12公斤", 2))
	// Output:
	// 12
}

// 从第二个码点开始删除两个码点。
func ExampleE文本删中间() {
	fmt.Println(ecore.E文本删中间("甲Go乙", 1, 2))
	// Output:
	// 甲乙
}

// 提取中文标题。
func ExampleE文本取出文本中汉字() {
	fmt.Println(ecore.E文本取出文本中汉字("Go语言 2"))
	// Output:
	// 语言
}

// 分开显示表情和文字。
func ExampleE文本逐字分割() {
	fmt.Println(ecore.E文本逐字分割("甲🙂乙"))
	// Output:
	// [甲 🙂 乙]
}

// 按码点反转混排文本。
func ExampleE文本颠倒() {
	fmt.Println(ecore.E文本颠倒("Go语言"))
	// Output:
	// 言语oG
}

// 把序号补齐到四位。
func ExampleE文本自动补零() {
	fmt.Println(ecore.E文本自动补零("23", 4))
	// Output:
	// 0023
}

// 混合文本中含有小写字母。
func ExampleE文本是否为小写字母() {
	fmt.Println(ecore.E文本是否为小写字母("甲a2"))
	// Output:
	// true
}

// 混合文本中含有大写字母。
func ExampleE文本是否为大写字母() {
	fmt.Println(ecore.E文本是否为大写字母("甲A2"))
	// Output:
	// true
}

// 判断是否含有带大小写属性的字符。
func ExampleE文本是否为字母() {
	fmt.Println(ecore.E文本是否为字母("甲a"))
	// Output:
	// true
}

// 检测产品名中的数字。
func ExampleE文本是否为数字() {
	fmt.Println(ecore.E文本是否为数字("版本2"))
	// Output:
	// true
}

// 检测混排文本中的汉字。
func ExampleE文本是否为汉字() {
	fmt.Println(ecore.E文本是否为汉字("Go语言"))
	// Output:
	// true
}

// 保留字母并维持原顺序。
func ExampleE文本区分_只取字母() {
	fmt.Println(ecore.E文本区分_只取字母("Go语言2"))
	// Output:
	// Go
}

// 提取编号。
func ExampleE文本区分_只取数字() {
	fmt.Println(ecore.E文本区分_只取数字("编号A2026"))
	// Output:
	// 2026
}

// 提取汉字部分。
func ExampleE文本区分_只取汉子() {
	fmt.Println(ecore.E文本区分_只取汉子("Go语言2"))
	// Output:
	// 语言
}

// 区分货币、数学符号和标点。
func ExampleE文本区分_只取符号() {
	fmt.Println(ecore.E文本区分_只取符号("€8+3!"))
	// Output:
	// €+
}

// 只调整开头的第一个字母。
func ExampleE文本首字母改大写() {
	fmt.Println(ecore.E文本首字母改大写("goEfun"))
	// Output:
	// GoEfun
}

// 统计码点个数。
func ExampleE取文本字数() {
	fmt.Println(ecore.E取文本字数("A中🙂"))
	// Output:
	// 3
}

// 检查是否命中任一关键字。
func ExampleE判断文本() {
	fmt.Println(ecore.E判断文本("订单已发货", "付款", "发货"))
	// Output:
	// true
}

// 按参数顺序选择匹配词。
func ExampleE判断文本s() {
	fmt.Println(ecore.E判断文本s("甲乙丙", "丙", "甲"))
	// Output:
	// 丙
}

// 检测资源路径前缀。
func ExampleE判断文本前缀() {
	fmt.Println(ecore.E判断文本前缀("图片/猫.png", "图片/"))
	// Output:
	// true
}

// 识别文件扩展名。
func ExampleE判断文本后缀() {
	fmt.Println(ecore.E判断文本后缀("笔记.md", ".md"))
	// Output:
	// true
}

// 只将第一个单词的首字母改为大写。
func ExampleE文本单词首字母大写() {
	fmt.Println(ecore.E文本单词首字母大写("hello world"))
	// Output:
	// Hello world
}

// 将每个单词的首字母改为大写。
func ExampleE文本句子首字母大写() {
	fmt.Println(ecore.E文本句子首字母大写("hello world"))
	// Output:
	// Hello World
}

// 使用斜线标出换行位置。
func ExampleE文本自动换行() {
	fmt.Println(ecore.E文本自动换行("one two", 4, "/"))
	// Output:
	// one/two
}

// 查找重复元素第一次出现的位置。
func ExampleE文本搜索切片文本() {
	fmt.Println(ecore.E文本搜索切片文本([]string{"甲", "乙", "乙"}, "乙"))
	// Output:
	// 1
}

// 生成固定长度的大写字母。
func ExampleE文本取随机字母() {
	s := ecore.E文本取随机字母(8, 1)
	fmt.Println(len(s), regexp.MustCompile("^[A-Z]+$").MatchString(s))
	// Output:
	// 8 true
}

// 生成八位字母数字串。
func ExampleE文本取随机字母和数字() {
	s := ecore.E文本取随机字母和数字(8)
	fmt.Println(len(s), regexp.MustCompile("^[a-zA-Z0-9]+$").MatchString(s))
	// Output:
	// 8 true
}

// 生成八位数字串。
func ExampleE文本取随机数字() {
	s := ecore.E文本取随机数字(8)
	fmt.Println(len(s), regexp.MustCompile("^[0-9]+$").MatchString(s))
	// Output:
	// 8 true
}

// 验证随机姓氏的码点数。
func ExampleE文本取随机姓氏() {
	fmt.Println(utf8.RuneCountInString(ecore.E文本取随机姓氏()))
	// Output:
	// 1
}

// 读取相同字节数和匹配百分比。
func ExampleE文本相似文本() {
	var 比例 float64
	相同 := ecore.E文本相似文本("abcd", "abce", &比例)
	fmt.Println(相同, 比例)
	// Output:
	// 3 75
}

// 打乱文本并核对码点总数。
func ExampleE文本随机文本() {
	fmt.Println(utf8.RuneCountInString(ecore.E文本随机文本("Go语言")))
	// Output:
	// 4
}
