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
		if !转换数值块(in[1:25], dst, false) {
			t.Fatalf("拒绝解码 %T", dst)
		}
		got, err := binary.Append(nil, binary.LittleEndian, dst)
		if err != nil || !bytes.Equal(got, raw) || !bytes.Equal(in[1:25], raw) {
			t.Fatalf("%T 解码后得到 %x，期望 %x，错误 %v", dst, got, raw, err)
		}
		out := bytes.Repeat([]byte{0x44}, len(in))
		out[0], out[len(out)-1] = 0x55, 0xaa
		if !转换数值块(out[1:25], dst, true) || !bytes.Equal(out, in) {
			t.Fatalf("%T 编码后得到 %x，期望 %x", dst, out, in)
		}
	}
	if 转换数值块(raw, []byte{1}, true) {
		t.Fatal("带长度前缀的字节集不能按定宽切片转换")
	}
}
