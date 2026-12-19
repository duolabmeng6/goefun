package console

import (
	"fmt"
	"strings"
)

// E调试输出 将参数写到标准输出并换行，字符串直接输出，其他值附带 Go 类型名。
func E调试输出(a ...interface{}) {
	parts := make([]string, len(a))
	for i, v := range a {
		if s, ok := v.(string); ok {
			parts[i] = s
		} else {
			parts[i] = fmt.Sprintf("%T(%v)", v, v)
		}
	}
	fmt.Println(strings.Join(parts, " "))
}

// E调试输出格式化 按 [fmt.Printf] 的格式把参数写到标准输出，换行符由格式串指定。
func E调试输出格式化(s string, a ...interface{}) {
	fmt.Printf(s, a...)
}
