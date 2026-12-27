//go:build !purego

package file

import (
	"bufio"
	"encoding/binary"
	"io"
	"runtime"
	"unsafe"
)

// 定宽元素 只接受编码宽度与内存步长相等、无指针且每一种位模式都有效的内置类型。
// []byte 有独立的长度前缀，int、uint、bool 及用户定义的类型不能加入。
type 定宽元素 interface {
	int8 | int16 | uint16 | int32 | uint32 | int64 | uint64 | float32 | float64
}

var 原生小端 = binary.NativeEndian.Uint16([]byte{1, 0}) == 1

// 数值视图 将小端平台的定宽数组按字节借用到本次同步读写结束，不能留存在文件对象中。
// 长度和容量只覆盖原切片实际使用的元素。写文件时只读该视图，读文件时使用全新切片。
func 数值视图[T 定宽元素](s []T) []byte {
	if len(s) == 0 {
		return nil
	}
	// 同一分配内从首元素开始缩小对齐要求。Go 切片中相邻元素的距离为 Sizeof(T)。
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*int(unsafe.Sizeof(s[0])))
}

// 借用数值字节 只借用内置定宽数值切片。编码时只读，解码时只传入新建的临时切片。
func 借用数值字节(v any) ([]byte, bool) {
	if !原生小端 {
		return nil, false
	}
	switch s := v.(type) {
	case []int8:
		return 数值视图(s), true
	case []int16:
		return 数值视图(s), true
	case []uint16:
		return 数值视图(s), true
	case []int32:
		return 数值视图(s), true
	case []uint32:
		return 数值视图(s), true
	case []int64:
		return 数值视图(s), true
	case []uint64:
		return 数值视图(s), true
	case []float32:
		return 数值视图(s), true
	case []float64:
		return 数值视图(s), true
	}
	return nil, false
}

// 尝试读数值 只处理单个定宽切片指针。第一个返回值区分已处理的失败和应走通用解码的类型。
func 尝试读数值(h *打开项, 剩余 int, v any) (handled, ok bool) {
	if !原生小端 {
		return false, false
	}
	switch dst := v.(type) {
	case *[]int8:
		return true, 读数值切片(h, 剩余, dst)
	case *[]int16:
		return true, 读数值切片(h, 剩余, dst)
	case *[]uint16:
		return true, 读数值切片(h, 剩余, dst)
	case *[]int32:
		return true, 读数值切片(h, 剩余, dst)
	case *[]uint32:
		return true, 读数值切片(h, 剩余, dst)
	case *[]int64:
		return true, 读数值切片(h, 剩余, dst)
	case *[]uint64:
		return true, 读数值切片(h, 剩余, dst)
	case *[]float32:
		return true, 读数值切片(h, 剩余, dst)
	case *[]float64:
		return true, 读数值切片(h, 剩余, dst)
	}
	return false, false
}

// 读数值切片 先按剩余字节数预检，再将新切片一次性提交给调用方。失败不改变原数组或文件位置。
func 读数值切片[T 定宽元素](h *打开项, 剩余 int, dst *[]T) bool {
	var zero T
	if dst == nil || len(*dst) > 剩余/int(unsafe.Sizeof(zero)) {
		return false
	}
	next := make([]T, len(*dst))
	data := 数值视图(next)
	pos := h.位置
	// Windows 按实际请求范围检查其他进程的锁。记录后还有数据时，短尾块的预读
	// 也可能碰到锁，须与通用解码使用相同的分段、预读和文件边界。
	var r *bufio.Reader
	if runtime.GOOS == "windows" && h.磁盘 != nil && len(data) < 剩余 {
		r = bufio.NewReader(io.NewSectionReader(h, int64(pos), int64(剩余)))
	}
	for len(data) > 0 {
		part := data
		if h.磁盘 != nil && len(part) > 数值块字节 {
			part = part[:数值块字节]
		}
		if r != nil {
			if _, err := io.ReadFull(r, part); err != nil {
				return false
			}
		} else if n, err := h.ReadAt(part, int64(pos)); err != nil || n != len(part) {
			return false
		}
		pos += len(part)
		data = data[len(part):]
	}
	*dst = next
	h.位置 = pos
	return true
}
