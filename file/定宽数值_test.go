package file

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// Test转换数值块 即使本机通常使用小端视图，也逐个核对通用转换的字节序和前后哨兵。
func Test转换数值块(t *testing.T) {
	// 同一段字节在不同宽度下含负数、负零和带有效载荷的 NaN。
	raw := []byte{0, 0, 0, 0x80, 0x21, 0, 0xc0, 0x7f, 0, 0, 0, 0, 0, 0, 0, 0x80, 0xab, 0, 0, 0, 0, 0, 0xf8, 0x7f}
	for _, dst := range []any{
		make([]int8, 24), make([]int16, 12), make([]uint16, 12),
		make([]int32, 6), make([]uint32, 6), make([]float32, 6),
		make([]int64, 3), make([]uint64, 3), make([]float64, 3),
	} {
		in := append(append([]byte{0x55}, raw...), 0xaa)
		if !读数值块(in[1:25], dst) {
			t.Fatalf("拒绝解码 %T", dst)
		}
		got, err := binary.Append(nil, binary.LittleEndian, dst)
		if err != nil || !bytes.Equal(got, raw) || !bytes.Equal(in[1:25], raw) {
			t.Fatalf("%T 解码后得到 %x，期望 %x，错误 %v", dst, got, raw, err)
		}
		out := bytes.Repeat([]byte{0x44}, len(in))
		out[0], out[len(out)-1] = 0x55, 0xaa
		if !写数值块(out[1:25], dst) || !bytes.Equal(out, in) {
			t.Fatalf("%T 编码后得到 %x，期望 %x", dst, out, in)
		}
	}
	if 写数值块(raw, []byte{1}) {
		t.Fatal("带长度前缀的字节集不能按定宽切片转换")
	}
}

// Test数值块尾部 在常见分组宽度和 64 KiB 边界两侧，对照字符串与可编辑字节来源。
func Test数值块尾部(t *testing.T) {
	核对数值块尾部[int8](t)
	核对数值块尾部[int16](t)
	核对数值块尾部[uint16](t)
	核对数值块尾部[int32](t)
	核对数值块尾部[uint32](t)
	核对数值块尾部[int64](t)
	核对数值块尾部[uint64](t)
	核对数值块尾部[float32](t)
	核对数值块尾部[float64](t)
	if 读数值块("x", []byte{1}) || 读数值块([]byte{1}, []byte{1}) {
		t.Fatal("字节集须读长度前缀")
	}
}

// 核对数值块尾部 从偏移量一开始读写，要求输入、输出和两侧哨兵均与逐个元素的小端编码相符。
func 核对数值块尾部[T any](t *testing.T) {
	t.Helper()
	var zero T
	width := binary.Size(zero)
	full := 数值块字节 / width
	for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, full - 1, full, full + 1} {
		data := make([]byte, n*width+2)
		for i := range data {
			data[i] = byte(i*59 + i/17 + 0x8c)
		}
		save := bytes.Clone(data)
		end := len(data) - 1
		a, b := make([]T, n), make([]T, n)
		if !读数值块(data[1:end], a) || !读数值块(string(data[1:end]), b) || !bytes.Equal(data, save) {
			t.Fatalf("%T 长度 %d 读取失败或改动了输入", zero, n)
		}
		for _, v := range [][]T{a, b} {
			want, err := binary.Append(nil, binary.LittleEndian, v)
			if err != nil || !bytes.Equal(want, save[1:end]) {
				t.Fatalf("%T 长度 %d 读入的位模式不符", zero, n)
			}
			out := make([]byte, len(save))
			out[0], out[end] = save[0], save[end]
			if !写数值块(out[1:end], v) || !bytes.Equal(out, save) {
				t.Fatalf("%T 长度 %d 写入的位模式或哨兵不符", zero, n)
			}
		}
	}
}
