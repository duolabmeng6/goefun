package file

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
)

const 数值块字节 = 64 << 10

// 编码定宽数值 直接在缓冲区尾部按小端序编码一个数值。
func 编码定宽数值(b *bytes.Buffer, data any) bool {
	b.Grow(binary.Size(data))
	buf, err := binary.Append(b.AvailableBuffer(), binary.LittleEndian, data)
	if err != nil {
		return false
	}
	b.Write(buf)
	return true
}

// 编码数值切片 同步复制小端视图，或直接填充缓冲区的空闲部分。调用方已排除有长度前缀的字节集。
func 编码数值切片(b *bytes.Buffer, data any) bool {
	if raw, ok := 借用数值字节(data); ok {
		b.Write(raw)
		return true
	}
	n := binary.Size(data)
	b.Grow(n)
	block := b.AvailableBuffer()[:n]
	if !转换数值块(block, data, true) {
		return false
	}
	b.Write(block)
	return true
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
	return 转换数值块(block, data, false)
}

// 转换数值块 在内置数值切片和等长的小端字节块之间转换。encode 为真时写入 buf。
func 转换数值块(buf []byte, data any, encode bool) bool {
	switch v := data.(type) {
	case []int8:
		转换整数8(buf, v, encode)
	case []int16:
		转换整数16(buf, v, encode)
	case []uint16:
		转换整数16(buf, v, encode)
	case []int32:
		转换整数32(buf, v, encode)
	case []uint32:
		转换整数32(buf, v, encode)
	case []int64:
		转换整数64(buf, v, encode)
	case []uint64:
		转换整数64(buf, v, encode)
	case []float32:
		if encode {
			for i, x := range v {
				binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(x))
			}
		} else {
			for i := range v {
				v[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[i*4:]))
			}
		}
	case []float64:
		if encode {
			for i, x := range v {
				binary.LittleEndian.PutUint64(buf[i*8:], math.Float64bits(x))
			}
		} else {
			for i := range v {
				v[i] = math.Float64frombits(binary.LittleEndian.Uint64(buf[i*8:]))
			}
		}
	default:
		return false
	}
	return true
}

// 转换整数8 保留有符号字节的位模式。无符号字节按长度前缀单独处理。
func 转换整数8(buf []byte, data []int8, encode bool) {
	if encode {
		for _, x := range data {
			buf[0] = byte(x)
			buf = buf[1:]
		}
	} else {
		for i := range data {
			data[i] = int8(buf[0])
			buf = buf[1:]
		}
	}
}

// 转换整数16 按位保留有符号和无符号的 16 位值。
func 转换整数16[T int16 | uint16](buf []byte, data []T, encode bool) {
	if encode {
		for _, x := range data {
			binary.LittleEndian.PutUint16(buf, uint16(x))
			buf = buf[2:]
		}
	} else {
		for i := range data {
			data[i] = T(binary.LittleEndian.Uint16(buf))
			buf = buf[2:]
		}
	}
}

// 转换整数32 按位保留有符号和无符号的 32 位值。
func 转换整数32[T int32 | uint32](buf []byte, data []T, encode bool) {
	if encode {
		for _, x := range data {
			binary.LittleEndian.PutUint32(buf, uint32(x))
			buf = buf[4:]
		}
	} else {
		for i := range data {
			data[i] = T(binary.LittleEndian.Uint32(buf))
			buf = buf[4:]
		}
	}
}

// 转换整数64 按位保留有符号和无符号的 64 位值。
func 转换整数64[T int64 | uint64](buf []byte, data []T, encode bool) {
	if encode {
		for _, x := range data {
			binary.LittleEndian.PutUint64(buf, uint64(x))
			buf = buf[8:]
		}
	} else {
		for i := range data {
			data[i] = T(binary.LittleEndian.Uint64(buf))
			buf = buf[8:]
		}
	}
}
