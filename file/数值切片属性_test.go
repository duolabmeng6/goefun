package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test数值切片属性 以逐个写入的字节为准，检查整数边界、负零、无穷值和 NaN 的有效载荷。
func Test数值切片属性(t *testing.T) {
	对照文件(t, func(t *testing.T, h int) {
		id, dst := byte(0), []uint32{0}
		if !file.E写出字节集(h, []byte{9, 1, 2, 3, 4}) || !file.E移到文件首(h) ||
			!file.E读入数据(h, &id, &dst) || id != 9 || dst[0] != 0x04030201 || file.E取读写位置(h) != 5 {
			t.Fatalf("前导字段后仍有 4 个字节可读，得到 %d 和 %v", id, dst)
		}
		核对数值切片(t, h, []int8{-128, 0, 127})
		核对数值切片(t, h, []int16{math.MinInt16, 0, math.MaxInt16})
		核对数值切片(t, h, []uint16{0, 0x1234, math.MaxUint16})
		核对数值切片(t, h, []int32{math.MinInt32, 0, math.MaxInt32})
		核对数值切片(t, h, []uint32{0, 0x12345678, math.MaxUint32})
		核对数值切片(t, h, []int64{math.MinInt64, 0, math.MaxInt64})
		核对数值切片(t, h, []uint64{0, 0x123456789abcdef0, math.MaxUint64})
		核对数值切片(t, h, []float32{math.Float32frombits(1 << 31), math.Float32frombits(0x7fc04001), float32(math.Inf(1))})
		核对数值切片(t, h, []float64{math.Copysign(0, -1), math.Float64frombits(0x7ff8000000000005), math.Inf(-1)})
	})
}

// 核对数值切片 用可预读的前导字段、嵌套的空切片和末尾字段检查整条记录的位置与数据边界。
func 核对数值切片[T any](t *testing.T, h int, src []T) {
	t.Helper()
	var wire bytes.Buffer
	encode := func(v []T) {
		wire.Reset()
		for _, x := range v {
			testcheck.NoError(t, binary.Write(&wire, binary.LittleEndian, x))
		}
	}
	encode(src)
	start := file.E取读写位置(h)
	want := append(append([]byte{9}, wire.Bytes()...), 1, 0, 0, 0)
	if !file.E写出数据(h, byte(9), [2][]T{nil, src}, true) || !file.E移动读写位置(h, start) ||
		!bytes.Equal(file.E读入字节集(h, len(want)+1), want) {
		t.Fatalf("%T 写入不符，期望 %x", src, want)
	}
	dst := [2][]T{nil, make([]T, len(src))}
	prev := dst[1]
	var id byte
	var flag bool
	if !file.E移动读写位置(h, start) || !file.E读入数据(h, &id, &dst, &flag) ||
		id != 9 || !flag || dst[0] == nil || len(dst[0]) != 0 || file.E取读写位置(h) != start+len(want) {
		t.Fatalf("%T 混合记录未正确还原", src)
	}
	encode(dst[1])
	if !bytes.Equal(wire.Bytes(), want[1:len(want)-4]) || !reflect.DeepEqual(prev, make([]T, len(src))) || &prev[0] == &dst[1][0] {
		t.Fatalf("%T 读到 %x 或改变原缓冲区", src, wire.Bytes())
	}
}

// Test数值切片回滚属性 检查每一种短记录前缀和不支持的类型，失败时也不能改动原切片的底层数组。
func Test数值切片回滚属性(t *testing.T) {
	type 编号 uint16
	type 编号组 []uint16
	const recordSize = 10
	raw := []byte{1, 0, 2, 0, 3, 0, 4, 0, 5, 0, 6}
	for n := 0; n <= len(raw); n++ {
		h := file.E打开内存文件()
		if h <= 0 || !file.E写出字节集(h, raw[:n]) || !file.E移到文件首(h) {
			t.Fatal(n)
		}
		old := []uint16{9, 8, 7}
		for _, bad := range []any{&编号组{0}, &[]编号{0}} {
			dst := old
			if file.E写出数据(h, old, reflect.ValueOf(bad).Elem().Interface()) || file.E读入数据(h, &dst, bad) ||
				file.E取读写位置(h) != 0 || &dst[0] != &old[0] || file.E取文件长度(h) != n {
				t.Fatalf("接受自定义类型 %T 或未回滚，前缀长度 %d", bad, n)
			}
		}
		id, dst, end := uint16(6), old, uint16(4)
		ok := file.E读入数据(h, &id, &dst, &end)
		pos := file.E取读写位置(h)
		file.E关闭文件(h)
		if !reflect.DeepEqual(old, []uint16{9, 8, 7}) || ok != (n >= recordSize) {
			t.Fatalf("长度 %d，原缓冲变成 %v，结果 %t", n, old, ok)
		}
		if ok {
			if pos != recordSize || id != 1 || !reflect.DeepEqual(dst, []uint16{2, 3, 4}) || end != 5 {
				t.Fatalf("共 %d 字节，记录读到位置 %d，得到 %d、%v、%d", n, pos, id, dst, end)
			}
		} else if pos != 0 || id != 6 || end != 4 || &old[0] != &dst[0] {
			t.Fatalf("读到 %d 字节时未回滚", n)
		}
	}
}

// Test数值切片区域锁 检查预读、分块边界和记录两端的锁，其他文件号不能越过被锁字节。
func Test数值切片区域锁(t *testing.T) {
	src := make([]int32, (64<<10)/4+1)
	for i := range src {
		src[i] = int32(i + 1)
	}
	path := fixtureFile(t, "")
	a, b := file.E打开文件(path), file.E打开文件(path)
	defer file.E关闭文件(a)
	defer file.E关闭文件(b)
	testcheck.Requiref(t, file.E写出数据(a, byte(3), src, byte(4)), "准备数据失败")
	end := 1 + 4*len(src)
	for _, offset := range []int{0, 1, 4095, 4096, 65535, 65536, 65537, end - 1, end} {
		if !file.E移到文件首(b) || !file.E锁住文件(a, offset, 1) {
			t.Fatal(offset)
		}
		old := make([]int32, len(src))
		id, dst := byte(7), old
		ok := file.E读入数据(b, &id, &dst)
		pos := file.E取读写位置(b)
		if !file.E解锁文件(a, offset, 1) || ok != (offset == end) || !reflect.DeepEqual(old, make([]int32, len(src))) {
			t.Fatalf("锁位 %d，读取 %t，位置 %d", offset, ok, pos)
		}
		if ok {
			if pos != end || id != 3 || !reflect.DeepEqual(dst, src) || file.E读入文本(b, 1) != "\x04" {
				t.Fatal("相邻锁影响本次读取")
			}
		} else if pos != 0 || id != 7 || &old[0] != &dst[0] {
			t.Fatalf("锁位 %d 读取失败未回滚", offset)
		}
	}
}
