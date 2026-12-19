package etext_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/etext"
)

// 统计含中文和表情的码点数。
func ExampleE取文本长度() {
	fmt.Println(etext.E取文本长度("Go语言🙂"))
	// Output:
	// 5
}

// 读取订单号的地区前缀。
func ExampleE取文本左边() {
	fmt.Println(etext.E取文本左边("华东-2026", 2))
	// Output:
	// 华东
}

// 仅显示编号的最后四位。
func ExampleE取文本右边() {
	fmt.Println(etext.E取文本右边("订单A1234", 4))
	// Output:
	// 1234
}

// 从第二个码点开始取两个码点。
func ExampleE取文本中间() {
	fmt.Println(etext.E取文本中间("学Go语言", 1, 2))
	// Output:
	// Go
}

// 忽略大小写，找到第一个匹配的位置。
func ExampleE寻找文本() {
	fmt.Println(etext.E寻找文本("学Go写Go", "go", 1, true))
	// Output:
	// 2
}

// 在全文中查找最后一个分隔符的偏移。
func ExampleE倒找文本() {
	fmt.Println(etext.E倒找文本("文档/入门/示例", "/", 0, false))
	// Output:
	// 5
}
