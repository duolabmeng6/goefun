package file

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

var 数值样本 = []any{int8(0), int16(0), uint16(0), int32(0), uint32(0), int64(0), uint64(0), float32(0), float64(0)}

// Test转换数值块 检查负数、负零和带有效载荷的 NaN 在整组与尾部的位模式。
func Test转换数值块(t *testing.T) {
	raw := []byte{0, 0, 0, 0x80, 0x21, 0, 0xc0, 0x7f, 0, 0, 0, 0, 0, 0, 0, 0x80, 0xab, 0, 0, 0, 0, 0, 0xf8, 0x7f}
	for _, x := range 数值样本 {
		核对数值块(t, x, raw)
		核对数值块(t, x, bytes.Repeat(raw, 3))
	}
	if 写数值块(raw, []byte{1}) || 读数值块("x", []byte{1}) || 读数值块([]byte{1}, []byte{1}) {
		t.Fatal("字节集须使用长度前缀")
	}
}

// Test数值块尾部 在常见分组宽度和 64 KiB 边界两侧，对照字符串与可编辑字节来源。
func Test数值块尾部(t *testing.T) {
	for _, x := range 数值样本 {
		width := binary.Size(x)
		full := 数值块字节 / width
		for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, full - 1, full, full + 1} {
			data := make([]byte, n*width)
			for i := range data {
				data[i] = byte((i+1)*59 + (i+1)/17 + 0x8c)
			}
			核对数值块(t, x, data)
		}
	}
}

// 核对数值块 从偏移量一开始读写，要求输入、输出和两侧哨兵与标准库小端编码相符。
func 核对数值块(t *testing.T, x any, raw []byte) {
	t.Helper()
	n := len(raw) / binary.Size(x)
	newSlice := func() any { return reflect.MakeSlice(reflect.SliceOf(reflect.TypeOf(x)), n, n).Interface() }
	save := append(append([]byte{0x55}, raw...), 0xaa)
	in := bytes.Clone(save)
	end := len(in) - 1
	a, b := newSlice(), newSlice()
	if !读数值块(in[1:end], a) || !读数值块(string(in[1:end]), b) || !bytes.Equal(in, save) {
		t.Fatalf("%T 长度 %d 读取失败或改动了输入", x, n)
	}
	for _, v := range []any{a, b} {
		got, err := binary.Append(nil, binary.LittleEndian, v)
		if err != nil || !bytes.Equal(got, raw) {
			t.Fatalf("%T 长度 %d 读入的位模式不符，错误 %v", x, n, err)
		}
		out := bytes.Repeat([]byte{0x44}, len(save))
		out[0], out[end] = save[0], save[end]
		if !写数值块(out[1:end], v) || !bytes.Equal(out, save) {
			t.Fatalf("%T 长度 %d 写入的位模式或哨兵不符", x, n)
		}
	}
}
