package value_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v3/value"
)

// Fuzz小端位模式 核对整数和浮点数都保留八字节的原始位，包括负零和 NaN 的载荷。
func Fuzz小端位模式(f *testing.F) {
	for _, u := range []uint64{0, 1, 1 << 63, math.MaxUint64, 0x0102030405060708, 0x7ff8000000000012} {
		f.Add(u)
	}
	f.Fuzz(func(t *testing.T, u uint64) {
		var raw [8]byte
		binary.LittleEndian.PutUint64(raw[:], u)
		for _, in := range []any{u, int64(u), math.Float64frombits(u)} {
			if got := value.E到字节集(in); !bytes.Equal(got, raw[:]) {
				t.Fatalf("%T 位模式 %016x 得到 %x，期望 %x", in, u, got, raw)
			}
		}
		for n := 0; n <= len(raw); n++ {
			want := u & (uint64(1)<<(8*n) - 1)
			if got := value.E到整数64位(raw[:n]); got != int64(want) {
				t.Fatalf("%x 得到 %d，期望 %d", raw[:n], got, int64(want))
			}
			if got := math.Float64bits(value.E到数值(raw[:n])); got != want {
				t.Fatalf("%x 得到位模式 %x，期望 %x", raw[:n], got, want)
			}
		}
		if binary.LittleEndian.Uint64(raw[:]) != u {
			t.Fatalf("转换改写了输入 %016x", u)
		}
	})
}

// Test字节编码边界 验证平台整数选宽、逐项压缩和整组回退的字节表示。
func Test字节编码边界(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want []byte
	}{
		{nil, nil}, {(*int32)(nil), []byte("<nil>")}, {[]int(nil), []byte{}}, {[]byte(nil), nil},
		{-300, []byte{212}}, {127, []byte{127}}, {128, []byte{128, 0}},
		{32768, []byte{0, 128, 0, 0}}, {uint(255), []byte{255}}, {uint(256), []byte{0, 1}},
		{[]any{"0x10", nil, true, 4.9}, []byte{16, 0, 1, 4}},
		{[2]int64{1<<32 + 1, 255}, []byte{1, 255}},
		{[]uint16{255, 256}, []byte{255, 0, 0, 1}}, {[]int{256}, []byte("[256]")},
		{map[string]int{"a": 1}, []byte("{\"a\":1}")}, {map[bool]int{true: 1}, nil},
	} {
		if got := value.E到字节集(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%#v 得到 %#v，期望 %#v", tc.in, got, tc.want)
		}
	}
	array := [2]uint16{1, 2}
	if got := value.E到字节集(&array); !bytes.Equal(got, []byte{1, 2}) {
		t.Errorf("数组指针得到 %x，期望 0102", got)
	}
	data := []byte("123456789")
	if b := value.E到字节集(data); len(b) != len(data) || &b[0] != &data[0] {
		t.Error("原字节切片应直接返回")
	}
	if got := value.E到整数64位(data); got != 0x3837363534333231 {
		t.Errorf("超过八字节时得到 %x，期望只取前八字节", got)
	}
}

type conversions struct{}

// Bytes 返回专用于字节集的内容。
func (conversions) Bytes() []byte { return []byte("字节") }

// Int64 让有符号整数的转换结果与文本不同。
func (conversions) Int64() int64 { return -27 }

// Uint64 检验无符号转换后是否只保留低八位。
func (conversions) Uint64() uint64 { return 258 }

// Float64 让浮点转换结果与整数和文本都不同。
func (conversions) Float64() float64 { return 3.5 }

// String 提供优先于 Error 的文本。
func (conversions) String() string { return "5" }

// Error 提供用于区分调用顺序的错误文本。
func (conversions) Error() string { return "6" }

// Test自定义转换 验证每个入口优先调用其对应的方法。
func Test自定义转换(t *testing.T) {
	v := conversions{}
	if b, s := value.E到字节集(v), value.E到文本(v); string(b) != "字节" || s != "5" {
		t.Errorf("自定义字节集和文本得到 %q、%q，期望 字节、5", b, s)
	}
	if b, i, f := value.E到字节(v), value.E到整数(v), value.E到数值(v); b != 2 || i != -27 || f != 3.5 {
		t.Errorf("自定义数值转换得到 %d、%d、%g，期望 2、-27、3.5", b, i, f)
	}
}

// Test文本转换边界 检查带符号的十六进制、空值及复合值的默认表示。
func Test文本转换边界(t *testing.T) {
	for _, tc := range []struct {
		in any
		i  int64
		b  byte
	}{
		{"-0x10", -16, 0}, {"+0Xff", 255, 0}, {"0xff", 255, 255},
		{"010", 10, 10}, {" 1", 0, 0}, {"NaN", 0, 0}, {"1.9", 1, 1},
		{"9007199254740993", 9007199254740993, 1}, {[]byte("12"), 0x3231, '1'},
	} {
		if i, b := value.E到整数64位(tc.in), value.E到字节(tc.in); i != tc.i || b != tc.b {
			t.Errorf("%#v 得到 %d、%d，期望 %d、%d", tc.in, i, b, tc.i, tc.b)
		}
	}
	var zero time.Time
	type label string
	n := int32(-42)
	for _, tc := range []struct {
		in   any
		want string
	}{
		{zero, ""}, {&zero, zero.String()}, {(*time.Time)(nil), ""}, {errors.New("错误"), "错误"},
		{1e-8, "0.00000001"}, {float32(1.25), "1.25"}, {&n, "-42"}, {uint(0), "0"}, {label("中文"), "中文"},
		{[]int(nil), ""}, {[]int{1, 2}, "[1,2]"}, {map[bool]int{true: 1}, "map[true:1]"},
	} {
		if got := value.E到文本(tc.in); got != tc.want {
			t.Errorf("%#v 得到 %q，期望 %q", tc.in, got, tc.want)
		}
	}
}

// Test内置数值转换 核对基本类型到整数、字节及双精度浮点数的独立转换。
func Test内置数值转换(t *testing.T) {
	for _, tc := range []struct {
		in any
		i  int64
		f  float64
	}{
		{nil, 0, 0}, {false, 0, 0}, {true, 1, 0},
		{float32(257.25), 257, 257.25}, {float64(258.5), 258, 258.5},
		{int16(-456), -456, -456}, {uint64(math.MaxUint64), -1, 1 << 64},
	} {
		if i, b, f := value.E到整数64位(tc.in), value.E到字节(tc.in), value.E到数值(tc.in); i != tc.i || b != byte(tc.i) || f != tc.f {
			t.Errorf("%#v 得到 %d、%d、%g，期望 %d、%d、%g", tc.in, i, b, f, tc.i, byte(tc.i), tc.f)
		}
	}
}
