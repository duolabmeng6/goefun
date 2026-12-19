package value

import (
	"encoding/json"
	"github.com/gogf/gf/v2/util/gconv"
)

// E到字节集 按 GoFrame 的转换规则得到字节切片，文本使用其原始字节。
func E到字节集(value interface{}) []byte {
	return gconv.Bytes(value)
}

// E到字节 将值转换为无符号字节。整数超出范围时只保留低八位。
func E到字节(value interface{}) byte {
	return gconv.Byte(value)
}

// E到整数64位 将输入转成 int64，普通浮点数向零截断，无法解析的文本通常返回 0。
func E到整数64位(value interface{}) int64 {
	return gconv.Int64(value)
}

// E到整数 将输入转换为平台相关的 int，普通浮点数向零截断。需要固定位宽时使用 [E到整数64位]。
func E到整数(value interface{}) int {
	return gconv.Int(value)
}

// E到数值 将值转换为 float64，无法解析的数值文本通常返回 0，转换不报告错误。
func E到数值(value interface{}) float64 {
	return gconv.Float64(value)
}

// E到文本 按 GoFrame 的规则返回文本。nil 返回空串，字节切片视为原始字符串。
func E到文本(value interface{}) string {
	return gconv.String(value)
}

// E到Json 将值序列化为紧凑 JSON 文本，编码失败返回空串。
func E到Json(v interface{}) string {
	ujs, _ := json.Marshal(v)
	return string(ujs)
}

// E到Json美化 将值序列化为使用四个空格缩进的 JSON 文本，编码失败返回空串。
func E到Json美化(v interface{}) string {
	ujs, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return ""
	}
	return string(ujs)
}
