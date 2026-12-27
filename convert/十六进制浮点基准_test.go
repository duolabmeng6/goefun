package convert_test

import (
	"github.com/duolabmeng6/goefun/v2/convert"
	"strings"
	"testing"
)

// Benchmark十六进制浮点 保留仅出现 p 时的旧规则，并覆盖含 e 的数字和长尾无效格式。
func Benchmark十六进制浮点(b *testing.B) {
	for _, tc := range []struct {
		name, v string
		want    int64
	}{
		{"带小数", "-0X1.ep1", -3}, {"含字母", "0x1Ep0", 30}, {"仅含p", "0x1p4", 0}, {"不完整", "0xe", 0},
		{"长有效", "0x" + strings.Repeat("0", 1024) + "1.8p+1", 3},
		{"长无效", "0x" + strings.Repeat("0", 1024) + "1p4", 0},
	} {
		for _, x := range []struct {
			name string
			v    any
		}{{"文本", tc.v}, {"字节", []byte(tc.v)}} {
			b.Run(x.name+"/"+tc.name, func(b *testing.B) {
				b.ReportAllocs()
				var n int64
				for b.Loop() {
					n = convert.E到整数(x.v)
				}
				if n != tc.want {
					b.Fatalf("得到 %d，期望 %d", n, tc.want)
				}
			})
		}
	}
}
