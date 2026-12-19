package ecore

import (
	"github.com/gogf/gf/v2/util/gconv"
)

// E到字节集 使用 GoFrame 将值转为字节切片。字符串保留其原始字节。
func E到字节集(value interface{}) []byte {
	return gconv.Bytes(value)
}

// E到字节 将输入转换为单个无符号字节。整数超出范围时只保留低八位。
func E到字节(value interface{}) byte {
	return gconv.Byte(value)
}

// E到整数 将输入转换为 int64。普通浮点数向零截断，无法解析的数值文本通常返回 0。
func E到整数(value interface{}) int64 {
	return gconv.Int64(value)
}

// E到数值 将输入转换为 float64。无法解析的数值文本通常返回 0，转换不报告错误。
func E到数值(value interface{}) float64 {
	return gconv.Float64(value)
}

// E到文本 按 GoFrame 的转换规则返回字符串。nil 返回空串，字节切片按原始字节解释。
func E到文本(value interface{}) string {
	return gconv.String(value)
}

// E到结构体 将输入字段映射到目标结构体，成功时返回 nil。
//
// 第二个参数须提供可写指针。字段类型按 GoFrame 的转换规则处理，转换失败时返回错误。
func E到结构体(待转换的参数 interface{}, 结构体指针 interface{}) error {
	return gconv.Struct(待转换的参数, 结构体指针)
}
