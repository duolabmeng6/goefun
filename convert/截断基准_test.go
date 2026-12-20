package convert_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/convert"
)

// Benchmark截断 逐次校验常用整数、小数及无效输入的转换结果。
func Benchmark截断(b *testing.B) {
	for _, tc := range []struct {
		name string
		v    any
		want int64
	}{
		{"整数", int64(123456), 123456},
		{"十进制", "28005", 28005},
		{"浮点", float64(-12.8), -12},
		{"字节", []byte(" +0007.8  "), 7},
		{"小数", "23.199", 23},
		{"小数零", "23.00", 23},
		{"长整数", "9223372036854775806", 9223372036854775806},
		{"科学", "1.28345e5", 128345},
		{"无效", "bad", 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if n := convert.E到整数(tc.v); n != tc.want {
					b.Fatalf("得到 %d，期望 %d", n, tc.want)
				}
			}
		})
	}
}
