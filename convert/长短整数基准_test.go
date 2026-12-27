package convert_test

import (
	"github.com/duolabmeng6/goefun/v2/convert"
	"strings"
	"testing"
)

// Benchmark长短整数 对照文本与字节集。在计时前统一转换为接口，避免把调用端的分配计入解析。
func Benchmark长短整数(b *testing.B) {
	for _, tc := range []struct {
		name string
		text string
		want int64
	}{
		{"短整数", "-107", -107},
		{"带空格", "\u3000 +123456789.99\t", 123456789},
		{"长整数", "9223372036854775807", 9223372036854775807},
		{"三十二字节", strings.Repeat("0", 30) + "65", 65},
		{"三十三字节", strings.Repeat("0", 31) + "65", 65},
		{"小数", "213.991", 213},
		{"十六进制", "-0X1.ep1", -3},
		{"科学计数", "1.23456789e+05", 123456},
		{"长小数", "-13." + strings.Repeat("99", 512), -13},
		{"抵消指数", "87" + strings.Repeat("0", 1024) + "e-1024", 87},
		{"无效", "-123.0e++0", 0},
	} {
		for _, input := range []struct {
			name string
			v    any
		}{{"文本", tc.text}, {"字节", []byte(tc.text)}} {
			b.Run(input.name+"/"+tc.name, func(b *testing.B) {
				var got int64
				b.ReportAllocs()
				for b.Loop() {
					got = convert.E到整数(input.v)
				}
				if got != tc.want {
					b.Fatalf("得到 %d，期望 %d", got, tc.want)
				}
			})
		}
	}
}
