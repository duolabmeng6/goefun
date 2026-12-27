package file

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"reflect"
	"strings"
	"time"
)

// 读内存记录 在文件组锁内预检各字段，再按原顺序赋值。仅用于无其他文件号的内存文件。
// 不支持的记录由通用解码器处理。两个返回值分别表示已处理和成功。
func 读内存记录[T string | []byte](h *打开项, src T, fields []any) (handled, ok bool) {
	// 常见的短记录在栈上保存各字段的结束位置，长记录不额外分配下标表。
	var ends [16]int
	if len(fields) > len(ends) {
		return false, false
	}
	start := h.位置
	for i, dst := range fields {
		v := reflect.ValueOf(dst)
		if v.Kind() != reflect.Pointer || v.IsNil() {
			return true, false
		}
		data := src[start:]
		var n int
		switch dst.(type) {
		case *bool, *int, *uint, *int32, *uint32, *float32:
			n = 4
		case *int8, *uint8:
			n = 1
		case *int16, *uint16:
			n = 2
		case *int64, *uint64, *float64:
			n = 8
		case *time.Time:
			n = 8
			if len(data) < n || !有效天数(math.Float64frombits(binary.LittleEndian.Uint64([]byte(data[:n])))) {
				return true, false
			}
		case *string:
			if s, ok := any(data).(string); ok {
				n = strings.IndexByte(s, 0) + 1
			} else {
				n = bytes.IndexByte(any(data).([]byte), 0) + 1
			}
			if n == 0 {
				return true, false
			}
		case *[]byte:
			if len(data) < 4 {
				return true, false
			}
			// 内存文件上限为 256 MiB，负的 int32 按无符号数比较时必然越界。
			count := binary.LittleEndian.Uint32([]byte(data[:4]))
			if count > uint32(len(data)-4) {
				return true, false
			}
			n = 4 + int(count)
		case *[]int8, *[]int16, *[]uint16, *[]int32, *[]uint32, *[]int64, *[]uint64, *[]float32, *[]float64:
			x := v.Elem()
			width := int(x.Type().Elem().Size())
			if x.Len() > len(data)/width {
				return true, false
			}
			n = x.Len() * width
		default:
			return false, false
		}
		if n > len(data) {
			return true, false
		}
		start += n
		ends[i] = start
	}
	// 没有字段引用文件的可变存储。先后指向同一目标的字段仍由最后一个赋值决定。
	start = h.位置
	for i, dst := range fields {
		提交内存字段(src[start:ends[i]], len(src), dst)
		start = ends[i]
	}
	h.位置 = start
	return true, true
}

// 提交内存字段 只处理已验证类型和完整长度的字段。数值切片的长度不变，字节集长度取自记录。
func 提交内存字段[T string | []byte](data T, total int, dst any) {
	switch x := dst.(type) {
	case *bool:
		*x = binary.LittleEndian.Uint32([]byte(data)) != 0
	case *int:
		*x = int(int32(binary.LittleEndian.Uint32([]byte(data))))
	case *uint:
		*x = uint(binary.LittleEndian.Uint32([]byte(data)))
	case *time.Time:
		days := math.Float64frombits(binary.LittleEndian.Uint64([]byte(data)))
		*x = 还原日期(days)
	case *string:
		s := string(data[:len(data)-1])
		if _, immutable := any(data).(string); immutable && total > 16<<10 && len(s) < total/2 {
			s = strings.Clone(s)
		}
		*x = s
	case *[]byte:
		// 短记录保留 io.ReadAll 的容量约定。内存读取只可能以 EOF 结束。
		raw := data[4:]
		if len(raw) >= 512 {
			*x = append([]byte(nil), raw...)
		} else if s, ok := any(raw).(string); ok {
			*x, _ = io.ReadAll(strings.NewReader(s))
		} else {
			*x, _ = io.ReadAll(bytes.NewReader(any(raw).([]byte)))
		}
	case *[]int8:
		提交数值切片(data, x)
	case *[]int16:
		提交数值切片(data, x)
	case *[]uint16:
		提交数值切片(data, x)
	case *[]int32:
		提交数值切片(data, x)
	case *[]uint32:
		提交数值切片(data, x)
	case *[]int64:
		提交数值切片(data, x)
	case *[]uint64:
		提交数值切片(data, x)
	case *[]float32:
		提交数值切片(data, x)
	case *[]float64:
		提交数值切片(data, x)
	case *uint8:
		*x = data[0]
	case *int8:
		*x = int8(data[0])
	case *int16:
		*x = int16(binary.LittleEndian.Uint16([]byte(data)))
	case *uint16:
		*x = binary.LittleEndian.Uint16([]byte(data))
	case *int32:
		*x = int32(binary.LittleEndian.Uint32([]byte(data)))
	case *uint32:
		*x = binary.LittleEndian.Uint32([]byte(data))
	case *int64:
		*x = int64(binary.LittleEndian.Uint64([]byte(data)))
	case *uint64:
		*x = binary.LittleEndian.Uint64([]byte(data))
	case *float32:
		*x = math.Float32frombits(binary.LittleEndian.Uint32([]byte(data)))
	case *float64:
		*x = math.Float64frombits(binary.LittleEndian.Uint64([]byte(data)))
	}
}

// 提交数值切片 使用目标的原长度分配独立切片。调用方已经检查输入长度和元素类型。
func 提交数值切片[S string | []byte, T 定宽元素](data S, dst *[]T) {
	next := make([]T, len(*dst))
	if raw, ok := 借用数值字节(next); ok {
		copy(raw, data)
	} else {
		读数值块(data, next)
	}
	*dst = next
}
