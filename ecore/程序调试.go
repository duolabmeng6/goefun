package ecore

import (
	"fmt"
	"github.com/kr/pretty"
)

// E调试输出 使用 pretty 将参数写到标准输出并换行，部分类型会附带类型名。
func E调试输出(a ...interface{}) {
	pretty.Println(a...)
}

// E调试输出格式化 按 [fmt.Printf] 的格式把参数写到标准输出，换行符由格式串指定。
func E调试输出格式化(s string, a ...interface{}) {
	fmt.Printf(s, a...)
}
