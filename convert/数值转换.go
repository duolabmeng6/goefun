package convert

import (
	"strconv"
)

// E取十六进制文本 用小写十六进制表示整数，不带 0x 前缀，负数保留负号。
func E取十六进制文本(n int) string {
	return strconv.FormatInt(int64(n), 16)
}

// E取八进制文本 返回不带前缀的八进制文本，负数保留负号。
func E取八进制文本(n int) string {
	return strconv.FormatInt(int64(n), 8)
}

// E十六进制 按 [strconv.ParseInt] 的自动进制规则读取整数，解析错误会被忽略。
//
// 十六进制输入应以 0x 开头。无前缀的 10 按十进制解析，语法错误返回 0。
func E十六进制(s string) int {
	n, _ := strconv.ParseInt(s, 0, 0)
	return int(n)
}

// E二进制 将不含进制前缀的二进制文本解析为整数，允许正负号。忽略解析错误，语法错误时返回 0。
func E二进制(s string) int {
	n, _ := strconv.ParseInt(s, 2, 0)
	return int(n)
}
