// Package legacybytes 提供旧摘要和类型转换共用的小端字节编码。
package legacybytes

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"reflect"
)

// Encode 保留文本和字节切片的原始字节，nil 返回 nil。定宽值按小端序写入。
//
// int 和 uint 选用能容纳其上界的最小宽度，负 int 只取低八位。
// 空指针和不能按固定宽度编码的值使用 %v 的文本。
func Encode(value any) []byte {
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		return []byte(v)
	case []byte:
		return v
	case int:
		if v < 0 {
			return []byte{byte(v)}
		}
		return compact(uint64(v), bits.Len(uint(v))+1)
	case uint:
		return compact(uint64(v), bits.Len(v))
	}
	// binary.Write 对部分数值指针会直接解引用。
	if rv := reflect.ValueOf(value); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return fmt.Appendf(nil, "%v", value)
	}
	var b bytes.Buffer
	if err := binary.Write(&b, binary.LittleEndian, value); err != nil {
		return fmt.Appendf(nil, "%v", value)
	}
	return b.Bytes()
}

// compact 将含符号位在内的位数向上取整到 1、2、4 或 8 字节。
func compact(n uint64, width int) []byte {
	switch {
	case width <= 8:
		return []byte{byte(n)}
	case width <= 16:
		return binary.LittleEndian.AppendUint16(nil, uint16(n))
	case width <= 32:
		return binary.LittleEndian.AppendUint32(nil, uint32(n))
	default:
		return binary.LittleEndian.AppendUint64(nil, n)
	}
}
