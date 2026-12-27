package convert_test

import (
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// Benchmark标量转换 分开测量文本格式化和数值解析，保留小整数、极值、单精度、字符串等常用输入。
func Benchmark标量转换(b *testing.B) {
	for _, tc := range []struct {
		name   string
		value  any
		text   string
		number float64
	}{
		{"小整数", 27, "27", 27},
		{"有符号", int64(-123456789), "-123456789", -123456789},
		{"无符号", uint64(math.MaxUint64), "18446744073709551615", 1 << 64},
		{"逻辑", false, "false", 0},
		{"双精度", -1002.8125, "-1002.8125", -1002.8125},
		{"单精度", float32(0.1), "0.1", 0.1},
		{"文本", " -123.4 ", " -123.4 ", -123.4},
		{"字节", []byte("512.25"), "512.25", 512.25},
	} {
		b.Run("到文本/"+tc.name, func(b *testing.B) {
			var got string
			for b.Loop() {
				got = convert.E到文本(tc.value)
			}
			if got != tc.text {
				b.Fatalf("得到 %q，期望 %q", got, tc.text)
			}
		})
		b.Run("到数值/"+tc.name, func(b *testing.B) {
			var got float64
			for b.Loop() {
				got = convert.E到数值(tc.value)
			}
			if got != tc.number {
				b.Fatalf("得到 %g，期望 %g", got, tc.number)
			}
		})
	}
}
