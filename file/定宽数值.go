package file

import (
	"encoding/binary"
	"io"
	"math"
	"unsafe"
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
func 写数值块(buf []byte, data any) bool { return 转换数值块([]byte(nil), buf, data) }

// 读数值块 从等长的字节切片或字符串还原小端位模式。
func 读数值块[S string | []byte](buf S, data any) bool { return 转换数值块(buf, nil, data) }

// 转换数值块 按相同的类型集合分派读写，带长度前缀的字节集由调用方处理。
func 转换数值块[S string | []byte](src S, dst []byte, data any) bool {
	switch v := data.(type) {
	case []int8:
		转换切片(src, dst, v)
	case []int16:
		转换切片(src, dst, v)
	case []uint16:
		转换切片(src, dst, v)
	case []int32:
		转换切片(src, dst, v)
	case []uint32:
		转换切片(src, dst, v)
	case []int64:
		转换切片(src, dst, v)
	case []uint64:
		转换切片(src, dst, v)
	case []float32:
		转换切片(src, dst, v)
	case []float64:
		转换切片(src, dst, v)
	default:
		return false
	}
	return true
}

// 放数值 按类型位宽写入。Sizeof 只计算类型大小，不转换指针。
// T(1)/2 在整数类型中为 0，浮点类型中为 0.5，编译器可对具体类型直接消除分支。
// 浮点值按原宽度保存全部位，避免改变负零和 NaN 的有效载荷。
func 放数值[T 定宽元素](b []byte, x T) {
	switch unsafe.Sizeof(x) {
	case 1:
		b[0] = byte(x)
	case 2:
		binary.LittleEndian.PutUint16(b, uint16(x))
	case 4:
		if T(1)/2 != 0 {
			binary.LittleEndian.PutUint32(b, math.Float32bits(float32(x)))
		} else {
			binary.LittleEndian.PutUint32(b, uint32(x))
		}
	case 8:
		if T(1)/2 != 0 {
			binary.LittleEndian.PutUint64(b, math.Float64bits(float64(x)))
		} else {
			binary.LittleEndian.PutUint64(b, uint64(x))
		}
	}
}

// 取数值 以与放数值相同的类型和位宽还原一个元素。
func 取数值[T 定宽元素, S string | []byte](b S) T {
	switch unsafe.Sizeof(T(0)) {
	case 1:
		return T(b[0])
	case 2:
		return T(binary.LittleEndian.Uint16([]byte(b[:2])))
	case 4:
		u := binary.LittleEndian.Uint32([]byte(b[:4]))
		if T(1)/2 != 0 {
			return T(math.Float32frombits(u))
		}
		return T(u)
	default:
		u := binary.LittleEndian.Uint64([]byte(b[:8]))
		if T(1)/2 != 0 {
			return T(math.Float64frombits(u))
		}
		return T(u)
	}
}

// 转换切片 有目标字节块时写入，否则读取。每组八个元素共用一次边界检查。
// 空切片不读写任何字节。调用方已检查字节块与元素数相符。
func 转换切片[S string | []byte, T 定宽元素](src S, dst []byte, v []T) {
	w := int(unsafe.Sizeof(T(0)))
	if dst != nil {
		for len(v) >= 8 {
			_ = dst[8*w-1]
			放数值(dst, v[0])
			放数值(dst[w:], v[1])
			放数值(dst[2*w:], v[2])
			放数值(dst[3*w:], v[3])
			放数值(dst[4*w:], v[4])
			放数值(dst[5*w:], v[5])
			放数值(dst[6*w:], v[6])
			放数值(dst[7*w:], v[7])
			v, dst = v[8:], dst[8*w:]
		}
		for _, x := range v {
			放数值(dst, x)
			dst = dst[w:]
		}
		return
	}
	for len(v) >= 8 {
		_ = src[8*w-1]
		v[0] = 取数值[T](src)
		v[1] = 取数值[T](src[w:])
		v[2] = 取数值[T](src[2*w:])
		v[3] = 取数值[T](src[3*w:])
		v[4] = 取数值[T](src[4*w:])
		v[5] = 取数值[T](src[5*w:])
		v[6] = 取数值[T](src[6*w:])
		v[7] = 取数值[T](src[7*w:])
		v, src = v[8:], src[8*w:]
	}
	for i := range v {
		v[i] = 取数值[T](src)
		src = src[w:]
	}
}
