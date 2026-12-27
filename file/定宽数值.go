package file

import (
	"encoding/binary"
	"io"
	"math"
)

// 定宽元素 只接受编码宽度与内存步长相等、无指针且每一种位模式都有效的内置类型。
// []byte 有独立的长度前缀，int、uint、bool 及用户定义的类型不能加入。
type 定宽元素 interface {
	int8 | int16 | uint16 | int32 | uint32 | int64 | uint64 | float32 | float64
}

const 数值块字节 = 64 << 10

// 编码数值切片 同步复制小端视图，或直接填充记录的空闲部分。调用方已排除有长度前缀的字节集。
func 编码数值切片(buf []byte, data any, more []any) ([]byte, bool) {
	if raw, ok := 借用数值字节(data); ok {
		buf = 记录扩容(buf, len(raw), more)
		return append(buf, raw...), true
	}
	n := binary.Size(data)
	end := len(buf) + n
	next := 记录扩容(buf, n, more)[:end]
	return next, 写数值块(next[len(buf):], data)
}

// 解码定宽数值块 读满一块临时切片。不能借用字节视图时，复用同一字段的缓冲区按元素转换。
func 解码定宽数值块(r io.Reader, buf *[]byte, data any) bool {
	if raw, ok := 借用数值字节(data); ok {
		_, err := io.ReadFull(r, raw)
		return err == nil
	}
	n := binary.Size(data)
	if cap(*buf) < n {
		*buf = make([]byte, n)
	}
	block := (*buf)[:n]
	if _, err := io.ReadFull(r, block); err != nil {
		return false
	}
	return 读数值块(block, data)
}

// 写数值块 将内置定宽切片编码到等长的小端字节块。
// 每次检查四项的最后一个字节，随后按原顺序写满四项。末尾不足四项时逐项处理。
func 写数值块(buf []byte, data any) bool {
	switch v := data.(type) {
	case []int8:
		for len(v) >= 4 {
			_ = buf[3]
			buf[0] = byte(v[0])
			buf[1] = byte(v[1])
			buf[2] = byte(v[2])
			buf[3] = byte(v[3])
			v, buf = v[4:], buf[4:]
		}
		for _, x := range v {
			buf[0] = byte(x)
			buf = buf[1:]
		}
	case []int16:
		写整数16(buf, v)
	case []uint16:
		写整数16(buf, v)
	case []int32:
		写整数32(buf, v)
	case []uint32:
		写整数32(buf, v)
	case []int64:
		写整数64(buf, v)
	case []uint64:
		写整数64(buf, v)
	case []float32:
		for len(v) >= 4 {
			_ = buf[15]
			binary.LittleEndian.PutUint32(buf[0:4], math.Float32bits(v[0]))
			binary.LittleEndian.PutUint32(buf[4:8], math.Float32bits(v[1]))
			binary.LittleEndian.PutUint32(buf[8:12], math.Float32bits(v[2]))
			binary.LittleEndian.PutUint32(buf[12:16], math.Float32bits(v[3]))
			v, buf = v[4:], buf[16:]
		}
		for _, x := range v {
			binary.LittleEndian.PutUint32(buf, math.Float32bits(x))
			buf = buf[4:]
		}
	case []float64:
		for len(v) >= 4 {
			_ = buf[31]
			binary.LittleEndian.PutUint64(buf[0:8], math.Float64bits(v[0]))
			binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(v[1]))
			binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(v[2]))
			binary.LittleEndian.PutUint64(buf[24:32], math.Float64bits(v[3]))
			v, buf = v[4:], buf[32:]
		}
		for _, x := range v {
			binary.LittleEndian.PutUint64(buf, math.Float64bits(x))
			buf = buf[8:]
		}
	default:
		return false
	}
	return true
}

// 写整数16 保留同宽有符号和无符号整数的位模式。
func 写整数16[T int16 | uint16](buf []byte, v []T) {
	for len(v) >= 4 {
		_ = buf[7]
		binary.LittleEndian.PutUint16(buf[0:2], uint16(v[0]))
		binary.LittleEndian.PutUint16(buf[2:4], uint16(v[1]))
		binary.LittleEndian.PutUint16(buf[4:6], uint16(v[2]))
		binary.LittleEndian.PutUint16(buf[6:8], uint16(v[3]))
		v, buf = v[4:], buf[8:]
	}
	for _, x := range v {
		binary.LittleEndian.PutUint16(buf, uint16(x))
		buf = buf[2:]
	}
}

// 写整数32 保留同宽有符号和无符号整数的位模式。
func 写整数32[T int32 | uint32](buf []byte, v []T) {
	for len(v) >= 4 {
		_ = buf[15]
		binary.LittleEndian.PutUint32(buf[0:4], uint32(v[0]))
		binary.LittleEndian.PutUint32(buf[4:8], uint32(v[1]))
		binary.LittleEndian.PutUint32(buf[8:12], uint32(v[2]))
		binary.LittleEndian.PutUint32(buf[12:16], uint32(v[3]))
		v, buf = v[4:], buf[16:]
	}
	for _, x := range v {
		binary.LittleEndian.PutUint32(buf, uint32(x))
		buf = buf[4:]
	}
}

// 写整数64 保留同宽有符号和无符号整数的位模式。
func 写整数64[T int64 | uint64](buf []byte, v []T) {
	for len(v) >= 4 {
		_ = buf[31]
		binary.LittleEndian.PutUint64(buf[0:8], uint64(v[0]))
		binary.LittleEndian.PutUint64(buf[8:16], uint64(v[1]))
		binary.LittleEndian.PutUint64(buf[16:24], uint64(v[2]))
		binary.LittleEndian.PutUint64(buf[24:32], uint64(v[3]))
		v, buf = v[4:], buf[32:]
	}
	for _, x := range v {
		binary.LittleEndian.PutUint64(buf, uint64(x))
		buf = buf[8:]
	}
}

// 读数值块 从等长的字节切片或字符串还原小端位模式。
// 同一组内只需检查最后一个字节。每次只将当前值的字节交给标准库，避免复制整个字符串。
func 读数值块[S string | []byte](buf S, data any) bool {
	switch v := data.(type) {
	case []int8:
		for len(v) >= 4 {
			_ = buf[3]
			v[0] = int8(buf[0])
			v[1] = int8(buf[1])
			v[2] = int8(buf[2])
			v[3] = int8(buf[3])
			v, buf = v[4:], buf[4:]
		}
		for i := range v {
			v[i] = int8(buf[0])
			buf = buf[1:]
		}
	case []int16:
		读整数16(buf, v)
	case []uint16:
		读整数16(buf, v)
	case []int32:
		读整数32(buf, v)
	case []uint32:
		读整数32(buf, v)
	case []int64:
		读整数64(buf, v)
	case []uint64:
		读整数64(buf, v)
	case []float32:
		for len(v) >= 4 {
			_ = buf[15]
			v[0] = math.Float32frombits(binary.LittleEndian.Uint32([]byte(buf[0:4])))
			v[1] = math.Float32frombits(binary.LittleEndian.Uint32([]byte(buf[4:8])))
			v[2] = math.Float32frombits(binary.LittleEndian.Uint32([]byte(buf[8:12])))
			v[3] = math.Float32frombits(binary.LittleEndian.Uint32([]byte(buf[12:16])))
			v, buf = v[4:], buf[16:]
		}
		for i := range v {
			v[i] = math.Float32frombits(binary.LittleEndian.Uint32([]byte(buf[:4])))
			buf = buf[4:]
		}
	case []float64:
		for len(v) >= 4 {
			_ = buf[31]
			v[0] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(buf[0:8])))
			v[1] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(buf[8:16])))
			v[2] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(buf[16:24])))
			v[3] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(buf[24:32])))
			v, buf = v[4:], buf[32:]
		}
		for i := range v {
			v[i] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(buf[:8])))
			buf = buf[8:]
		}
	default:
		return false
	}
	return true
}

// 读整数16 保留同宽有符号和无符号整数的位模式。
func 读整数16[S string | []byte, T int16 | uint16](buf S, v []T) {
	for len(v) >= 4 {
		_ = buf[7]
		v[0] = T(binary.LittleEndian.Uint16([]byte(buf[0:2])))
		v[1] = T(binary.LittleEndian.Uint16([]byte(buf[2:4])))
		v[2] = T(binary.LittleEndian.Uint16([]byte(buf[4:6])))
		v[3] = T(binary.LittleEndian.Uint16([]byte(buf[6:8])))
		v, buf = v[4:], buf[8:]
	}
	for i := range v {
		v[i] = T(binary.LittleEndian.Uint16([]byte(buf[:2])))
		buf = buf[2:]
	}
}

// 读整数32 保留同宽有符号和无符号整数的位模式。
func 读整数32[S string | []byte, T int32 | uint32](buf S, v []T) {
	for len(v) >= 4 {
		_ = buf[15]
		v[0] = T(binary.LittleEndian.Uint32([]byte(buf[0:4])))
		v[1] = T(binary.LittleEndian.Uint32([]byte(buf[4:8])))
		v[2] = T(binary.LittleEndian.Uint32([]byte(buf[8:12])))
		v[3] = T(binary.LittleEndian.Uint32([]byte(buf[12:16])))
		v, buf = v[4:], buf[16:]
	}
	for i := range v {
		v[i] = T(binary.LittleEndian.Uint32([]byte(buf[:4])))
		buf = buf[4:]
	}
}

// 读整数64 保留同宽有符号和无符号整数的位模式。
func 读整数64[S string | []byte, T int64 | uint64](buf S, v []T) {
	for len(v) >= 4 {
		_ = buf[31]
		v[0] = T(binary.LittleEndian.Uint64([]byte(buf[0:8])))
		v[1] = T(binary.LittleEndian.Uint64([]byte(buf[8:16])))
		v[2] = T(binary.LittleEndian.Uint64([]byte(buf[16:24])))
		v[3] = T(binary.LittleEndian.Uint64([]byte(buf[24:32])))
		v, buf = v[4:], buf[32:]
	}
	for i := range v {
		v[i] = T(binary.LittleEndian.Uint64([]byte(buf[:8])))
		buf = buf[8:]
	}
}
