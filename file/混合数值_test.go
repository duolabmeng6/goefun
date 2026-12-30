package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test跨块数值字段 在不同宽度的定宽切片前后放置其他字段，覆盖预读和 64 KiB 分块的两侧。
func Test跨块数值字段(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		核对跨块数值[int8](t, h)
		核对跨块数值[int16](t, h)
		核对跨块数值[uint16](t, h)
		核对跨块数值[int32](t, h)
		核对跨块数值[uint32](t, h)
		核对跨块数值[int64](t, h)
		核对跨块数值[uint64](t, h)
		核对跨块数值[float32](t, h)
		核对跨块数值[float64](t, h)
	})
}

// 核对跨块数值 由标准库还原任意位模式，写完立刻改动源切片，再核对原始字节、读取和晚到的截断失败。
func 核对跨块数值[T any](t *testing.T, h int) {
	t.Helper()
	var zero T
	width := binary.Size(zero)
	chunk := (64 << 10) / width
	rng := rand.New(rand.NewSource(788))
	for _, n := range []int{0, 1, 4096/width + 1, chunk - 1, chunk, chunk + 1, 2*chunk + 3} {
		payload := make([]byte, n*width)
		rng.Read(payload)
		src := make([]T, n)
		if _, err := binary.Decode(payload, binary.LittleEndian, src); err != nil {
			t.Fatal(err)
		}
		start := file.E取读写位置(h)
		if !file.E写出数据(h, byte(0xa7), src, uint16(0x0321)) {
			t.Fatalf("写入 %T 长度 %d 失败", src, n)
		}
		clear(src)
		wire := append(append([]byte{0xa7}, payload...), 0x21, 0x03)
		if !file.E移动读写位置(h, start) || !bytes.Equal(file.E读入字节集(h, len(wire)+1), wire) {
			t.Fatalf("%T 长度 %d 的原始字节不符", src, n)
		}
		prev := make([]T, n+1)
		dst := prev[:n]
		id, tooLong := byte(9), uint32(18)
		if !file.E移动读写位置(h, start) || file.E读入数据(h, &id, &dst, &tooLong) || file.E取读写位置(h) != start || id != 9 || tooLong != 18 || cap(dst) != cap(prev) {
			t.Fatalf("%T 长度 %d 截断未回滚", src, n)
		}
		var tail uint16
		if !file.E读入数据(h, &id, &dst, &tail) || dst == nil || cap(dst) != n || id != 0xa7 || tail != 0x0321 || file.E取读写位置(h) != start+len(wire) {
			t.Fatalf("%T 长度 %d 完整读取失败", src, n)
		}
		got, err := binary.Append(nil, binary.LittleEndian, dst)
		if err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("%T 长度 %d 的位模式改变", src, n)
		}
		old, err := binary.Append(nil, binary.LittleEndian, prev)
		if err != nil || !bytes.Equal(old, make([]byte, len(old))) {
			t.Fatalf("%T 长度 %d 修改了旧切片", src, n)
		}
	}
}

// Fuzz混合数值记录 在一个标记和一个结束字段间写入两个数值切片。截断任意字节后，读取不可部分提交。
func Fuzz混合数值记录(f *testing.F) {
	f.Add([]byte{}, uint16(1))
	f.Add([]byte{0, 0, 0, 128, 1, 0, 192, 127, 1, 0, 0, 0}, uint16(2))
	f.Add([]byte("订单示例1234567890"), uint16(5))
	f.Fuzz(func(t *testing.T, data []byte, cut uint16) {
		if len(data) > 128<<10 {
			t.Skip()
		}
		data = data[:len(data)/8*8]
		a, c := make([]float32, len(data)/4), make([]uint64, len(data)/8)
		for i := range a {
			a[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
		}
		for i := range c {
			c[i] = binary.LittleEndian.Uint64(data[8*i:])
		}
		wire := append(append(append([]byte{0x74}, data...), data...), 0x43)
		h := file.E打开内存文件()
		testcheck.Requiref(t, h > 0, "创建失败")
		defer file.E关闭文件(h)
		if !file.E写出数据(h, byte(0x74), a, c, byte(0x43)) || !file.E移到文件首(h) || !bytes.Equal(file.E读入字节集(h, len(wire)+1), wire) {
			t.Fatal("写出格式不同")
		}
		limit := int(cut) % len(wire)
		short := file.E打开内存文件()
		testcheck.Requiref(t, short > 0, "创建失败")
		defer file.E关闭文件(short)
		testcheck.Requiref(t, file.E写出字节集(short, wire[:limit]) && file.E移到文件首(short), "准备截断输入失败")
		x, y := a, c
		head, tail := byte(1), byte(2)
		if file.E读入数据(short, &head, &x, &y, &tail) || file.E取读写位置(short) != 0 || head != 1 || tail != 2 ||
			len(a) > 0 && (&a[0] != &x[0] || &c[0] != &y[0]) {
			t.Fatal("读取截断数据时未回滚")
		}
		if !file.E移到文件首(h) || !file.E读入数据(h, &head, &x, &y, &tail) || head != 0x74 || tail != 0x43 || file.E取读写位置(h) != len(wire) {
			t.Fatal("完整记录读入错误")
		}
		xb, err := binary.Append(nil, binary.LittleEndian, x)
		yb, err2 := binary.Append(nil, binary.LittleEndian, y)
		testcheck.Requiref(t, err == nil && err2 == nil && bytes.Equal(xb, data) && bytes.Equal(yb, data), "位模式不一致")
	})
}
