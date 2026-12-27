package array_test

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/convert"
)

// 核对求和 按逐项调用公开转换命令的方式建立对照，保留本机整数宽度。
func 核对求和(t *testing.T, items []string) {
	t.Helper()
	var want int
	for _, s := range items {
		want += int(convert.E到整数(s))
	}
	for _, safe := range []bool{false, true} {
		original := slices.Clone(items)
		a := array.NewStrArrayFrom(original, safe)
		if got := a.Sum(); got != want || !slices.Equal(original, items) || !slices.Equal(a.Array, items) || (a.Array == nil) != (items == nil) {
			t.Fatalf("%d 项安全模式 %t 得到 %d，期望 %d 或输入改变", len(items), safe, got, want)
		}
	}
}

// Test数组求和 边界值截断、求和溢出、特殊格式、损坏编码和长十进制。
func Test数组求和(t *testing.T) {
	for _, items := range [][]string{
		nil, {}, {"1.9", "-2.9", "-.12", "3.14159e3", "  4.2  "},
		{"0X1.ep1", "\x00", "\xff12", "\u3000+77\t", "1_000", "001.23_4e+2", "-1e-1000", "42."},
		{"-9223372036854775808", "-1"}, {"9223372036854775807", "1"}, {"9223372036854775808", "-9223372036854775809"},
		{strconv.Itoa(math.MaxInt), "1", "2", strconv.Itoa(math.MinInt)},
		{"1" + strings.Repeat("0", 10000) + "e-10000", "4." + strings.Repeat("9", 10000)},
	} {
		核对求和(t, items)
	}
}

// Fuzz数组求和 用任意文本分段，逐一检查单项和整批转换。
func Fuzz数组求和(f *testing.F) {
	for _, s := range []string{"", "42,-7,0X1.ep1,\xe3", "1.234567890123456789e3,\u3000+5", "-9223372036854775808,-1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 16384 {
			t.Skip()
		}
		items := strings.SplitN(s, ",", 256)
		核对求和(t, items)
		for _, item := range items[:min(len(items), 4)] {
			核对求和(t, []string{item})
		}
	})
}
