package convert_test

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 核对标量转换 按原有的十进制往返路径取参考值，逐位核对符号零、非有限值和舍入结果。
func 核对标量转换(t *testing.T, v any, text string) {
	t.Helper()
	want, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		want = 0
	}
	if b, ok := v.(bool); ok && b {
		want = 1
	}
	if got := convert.E到文本(v); got != text {
		t.Fatalf("%T 的文本为 %q，期望 %q", v, got, text)
	}
	if got := convert.E到数值(v); math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("%T %q 得到位型 %016x，期望 %016x", v, text, math.Float64bits(got), math.Float64bits(want))
	}
}

// 核对标量位型 将同一组位分别作为有符号整数、无符号整数和两种精度的浮点数。
func 核对标量位型(t *testing.T, x uint64) {
	t.Helper()
	for _, v := range []any{int(x), int8(x), int16(x), int32(x), int64(x), uint(x), uint8(x), uint16(x), uint32(x), x, uintptr(x)} {
		核对标量转换(t, v, fmt.Sprint(v))
	}
	f, g := math.Float64frombits(x), math.Float32frombits(uint32(x))
	核对标量转换(t, f, strconv.FormatFloat(f, 'f', -1, 64))
	核对标量转换(t, g, strconv.FormatFloat(float64(g), 'f', -1, 32))
}

// Test标量转换属性 枚举有效精度边界和相邻浮点值的中点，再加入固定种子的非规则样本。
func Test标量转换属性(t *testing.T) {
	for i := range 64 {
		n := uint64(1) << i
		half := uint64(1) << max(0, i-53)
		for _, x := range []uint64{n, n - 1, n + 1, n + half - 1, n + half, n + half + 1, n + 3*half, n - half} {
			核对标量位型(t, x)
			核对标量位型(t, -x)
		}
	}
	src := rand.New(rand.NewSource(2808))
	for range 4096 {
		核对标量位型(t, src.Uint64())
	}
	for _, x := range []uint64{math.MaxUint64, 0x7ff0000000000001, 0xfff8000000000012, 0x7ff0000000000000, 0xfff0000000000000, 0x7fefffffffffffff, 0x8000000000000000, 0x7f800000, 0xff800000, 0x7f800001, 0x80000000} {
		核对标量位型(t, x)
	}
}

type 定制整数 int64
type 定制逻辑 bool
type 定制浮点 float64

// String 将自定义整数格式化为与底层值不同的十进制文本。
func (定制整数) String() string { return " 19.25 " }

// Format 写出自定义的逻辑值格式。
func (定制逻辑) Format(state fmt.State, verb rune) { fmt.Fprint(state, "-5.125") }

// Error 为自定义浮点类型提供错误文本。
func (定制浮点) Error() string { return "1e2" }

// Test标量转换边界 保持自定义格式优先级、单精度十进制语义和特殊值。
func Test标量转换边界(t *testing.T) {
	type 逻辑 bool
	for _, tc := range []struct {
		v    any
		text string
	}{
		{nil, ""}, {false, "false"}, {true, "true"}, {逻辑(true), "true"},
		{定制整数(7), " 19.25 "}, {定制逻辑(true), "-5.125"}, {定制浮点(11), "1e2"},
		{float32(0.1), "0.1"}, {float32(10000001024), "10000001000"},
		{[]byte(nil), ""}, {[]byte(" -0 "), " -0 "}, {[]byte("1e99999"), "1e99999"},
		{"\xff", "\xff"}, {"\u00a0-3.5\t", "\u00a0-3.5\t"}, {[]int{1, 2}, "[1,2]"},
	} {
		核对标量转换(t, tc.v, tc.text)
	}
}

// Fuzz标量转换 对照整数与浮点位型，并核对相同文本与原始字节输入。
func Fuzz标量转换(f *testing.F) {
	f.Add(uint64(1<<53+1), "1e30")
	f.Add(uint64(math.MaxUint64), " 0x1.fp+5 ")
	f.Add(uint64(0x7ff0000000000001), "-0")
	f.Fuzz(func(t *testing.T, x uint64, s string) {
		核对标量位型(t, x)
		if len(s) <= 4096 {
			核对标量转换(t, s, s)
			核对标量转换(t, []byte(s), s)
			testcheck.Requiref(t, convert.E到整数(s) == convert.E到整数([]byte(s)), "字节与文本截断不一致")
		}
	})
}
