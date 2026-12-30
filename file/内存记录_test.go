package file_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 写内存记录 在非零位置准备输入。覆盖前缀后文件使用可编辑的字节切片。
func 写内存记录(t *testing.T, data []byte, edit bool) int {
	t.Helper()
	h := file.E打开内存文件()
	testcheck.Requiref(t, h > 0, "创建内存文件失败")
	if !file.E写出字节集(h, []byte{11, 12, 13}, data) || edit && (!file.E移到文件首(h) || !file.E写出字节集(h, []byte{42})) || !file.E移动读写位置(h, 3) {
		file.E关闭文件(h)
		t.Fatal("写入记录失败")
	}
	return h
}

// Test内存基本字段 对照各宽度的原始字节，包括非零布尔、带符号的整数、负零、NaN 和文本中的 0x1a。
func Test内存基本字段(t *testing.T) {
	wire := []byte{1, 2, 3, 0xf4, 0x98, 0x76, 0x54, 0xd2, 0, 0x80, 0, 0, 0x84, 0xc5, 1, 0x86, 0xff, 0xfa,
		0xc3, 2, 1, 0x90, 1, 0, 3, 0x88, 1, 2, 3, 4, 5, 6, 7, 0xfa, 8, 7, 6, 5, 4, 3, 2, 0xdd,
		0x98, 0, 0xc0, 0x7f, 0, 0, 0, 0, 0, 0, 0, 0x80, 'a', 26, 0xff, 0}
	wire = binary.LittleEndian.AppendUint64(wire, math.Float64bits(25569.25))
	for _, edit := range []bool{false, true} {
		for n := 0; n <= len(wire); n++ {
			var i int
			var u uint
			var b bool
			var i8 int8
			var u8 uint8
			var i16 int16
			var u16 uint16
			var i32 int32
			var u32 uint32
			var i64 int64
			var u64 uint64
			var f32 float32
			var f64 float64
			var msg string
			var date time.Time
			fields := []any{&i, &u, &b, &i8, &u8, &i16, &u16, &i32, &u32, &i64, &u64, &f32, &f64, &msg, &date}
			h := 写内存记录(t, wire[:n], edit)
			ok := file.E读入数据(h, fields...)
			pos := file.E取读写位置(h)
			file.E关闭文件(h)
			if n < len(wire) {
				if ok || pos != 3 {
					t.Fatalf("长度 %d 截断后返回 %v，位置 %d", n, ok, pos)
				}
				for _, v := range fields {
					if !reflect.ValueOf(v).Elem().IsZero() {
						t.Fatalf("长度 %d 改动了 %T", n, v)
					}
				}
				continue
			}
			if !ok || pos != 3+n || int64(i) != int64(int32(binary.LittleEndian.Uint32(wire))) || u != 0xd2547698 || !b ||
				i8 != -124 || u8 != 197 || i16 != -31231 || u16 != 0xfaff || uint32(i32) != 0x900102c3 || u32 != 0x88030001 ||
				uint64(i64) != 0xfa07060504030201 || u64 != 0xdd02030405060708 || math.Float32bits(f32) != 0x7fc00098 ||
				math.Float64bits(f64) != 1<<63 || msg != "a\x1a\xff" || date != time.Unix(21600, 0).UTC() {
				t.Fatalf("改写 %v 完整记录还原错误，返回 %v，位置 %d", edit, ok, pos)
			}
		}
	}
}

// Test内存记录赋值顺序 重复目标以最后一次赋值为准。目标和旧切片元素可以同时出现在列表内。
func Test内存记录赋值顺序(t *testing.T) {
	for _, size := range []int{2, 15, 16, 17, 33} {
		wire := make([]byte, size+1)
		var x byte
		dst := make([]any, size)
		for i := range dst {
			dst[i] = &x
			wire[i] = byte(i + 1)
		}
		h := 写内存记录(t, wire, false)
		if !file.E读入数据(h, dst...) || x != byte(size) || file.E取读写位置(h) != size+3 {
			t.Errorf("重复 %d 次得到 %d", size, x)
		}
		file.E关闭文件(h)
	}
	h := 写内存记录(t, []byte{1, 0, 2, 0, 3, 0, 4, 0}, true)
	defer file.E关闭文件(h)
	old := []uint16{91}
	a := old
	if !file.E读入数据(h, &a, &a, &old[0]) || !slices.Equal(a, []uint16{2}) || old[0] != 3 || file.E取读写位置(h) != 9 {
		t.Fatalf("重复切片 %v，原切片 %v", a, old)
	}
	type 标识 uint16
	x := uint16(78)
	for _, bad := range []any{nil, (*int)(nil), (*[]int16)(nil), (*string)(nil), false, new(标识)} {
		if !file.E移动读写位置(h, 3) || file.E读入数据(h, &x, bad) || x != 78 || file.E取读写位置(h) != 3 {
			t.Fatalf("%T 使前一字段被提交", bad)
		}
	}
}

// Fuzz内存记录 在同一个文件位置对照普通记录和多一个零长数组的通用解码。两者应消费完全相同的字节。
func Fuzz内存记录(f *testing.F) {
	for _, n := range []int{0, 1, 480, 481, 511, 512, 513, 4094, 4095, 4096, 4097, 65537} {
		f.Add([]byte("示例\x1a"), bytes.Repeat([]byte{0x78}, n), uint64(0), uint32(0), false)
	}
	f.Add([]byte("a\x00"), []byte("xx"), math.Float64bits(math.NaN()), uint32(1), true)
	f.Add([]byte("123"), []byte("xx"), math.Float64bits(math.Inf(1)), uint32(0), false)
	f.Add([]byte{0xff}, []byte("abc"), math.Float64bits(25569.75), uint32(0), true)
	f.Fuzz(func(t *testing.T, name, payload []byte, bits uint64, cut uint32, edit bool) {
		if len(name)+len(payload) > 128<<10 {
			t.Skip()
		}
		order := binary.LittleEndian
		raw := append(append([]byte{0xac}, name...), 0)
		raw = order.AppendUint32(raw, uint32(len(payload)))
		raw = append(raw, payload...)
		raw = order.AppendUint64(raw, bits)
		raw = append(raw, 0xf1, 0xc6, 0x03, 0x80, 1, 2, 3, 4, 5, 6, 7, 8, 9)
		raw = raw[:len(raw)-int(cut%uint32(len(raw)+1))]
		h := 写内存记录(t, raw, edit)
		defer file.E关闭文件(h)
		type result struct {
			ok   bool
			pos  int
			id   byte
			msg  string
			blob []byte
			cap  int
			date time.Time
			flag bool
			nums []uint32
		}
		read := func(general bool) result {
			testcheck.Requiref(t, file.E移动读写位置(h, 3), "无法复位")
			old := []uint32{5, 6}
			blob := []byte{3, 4}
			r := result{id: 7, msg: "旧值", blob: blob, nums: old}
			dst := []any{&r.id, &r.msg, &r.blob, &r.date, &r.flag, &r.nums}
			if general {
				dst = append(dst, new([0]byte))
			}
			r.ok = file.E读入数据(h, dst...)
			r.pos = file.E取读写位置(h)
			r.cap = cap(r.blob)
			testcheck.Requiref(t, slices.Equal(old, []uint32{5, 6}) && bytes.Equal(blob, []byte{3, 4}), "原切片被修改")
			if !r.ok && (r.pos != 3 || r.id != 7 || r.msg != "旧值" || !r.date.IsZero() || r.flag || len(r.nums) != 2 || &r.nums[0] != &old[0] || len(r.blob) != 2 || &r.blob[0] != &blob[0]) {
				t.Fatal("失败后更改了目标或位置")
			}
			return r
		}
		a, b := read(false), read(true)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("内存记录与通用解码不一致，返回 %v/%v，位置 %d/%d，字节集长度 %d/%d，容量 %d/%d", a.ok, b.ok, a.pos, b.pos, len(a.blob), len(b.blob), a.cap, b.cap)
		}
	})
}

// Test内存记录隔离 覆盖跨块的原文和可编辑文件。改写文件或结果切片都不能影响另一方。
func Test内存记录隔离(t *testing.T) {
	raw := append([]byte("首段\x00"), make([]byte, 65540)...)
	raw[len("首段")+1], raw[len(raw)-1] = 1, 0x80
	for _, edit := range []bool{false, true} {
		h := 写内存记录(t, raw, edit)
		dst := make([]uint32, 65540/4)
		var s string
		if !file.E读入数据(h, &s, &dst) || s != "首段" || dst[0] != 1 || dst[len(dst)-1] != 1<<31 || file.E取读写位置(h) != 3+len(raw) {
			t.Fatalf("改写 %v 大记录还原错误", edit)
		}
		clear(dst)
		testcheck.Requiref(t, file.E移动读写位置(h, 3) && bytes.Equal(file.E读入字节集(h, len(raw)), raw), "修改结果改动了文件内容")
		testcheck.Requiref(t, file.E移动读写位置(h, 3) && file.E写出文本(h, "替换") && s == "首段", "修改文件改变了已读文本")
		file.E关闭文件(h)
	}
}
