package core_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark长片段 测量取左、取右、取中和删右。计时后用 []rune 切片核对每项的最后一次结果。
func Benchmark长片段(b *testing.B) {
	for _, tc := range 长文样本() {
		s, r := tc.s, []rune(tc.s)
		n := int64(len(r))
		k := 7 * n / 8
		for _, op := range []struct {
			name string
			want []rune
			run  func() string
		}{
			{"取左", r[:k], func() string { return core.E取文本左边(s, k) }},
			{"取右", r[n-k:], func() string { return core.E取文本右边(s, k) }},
			{"取中", r[n/8 : n/8+n/2], func() string { return core.E取文本中间(s, n/8, n/2) }},
			{"删右", r[:n-k], func() string { return core.E文本删右边(s, k) }},
		} {
			b.Run(tc.name+"/"+op.name, func(b *testing.B) {
				want := string(op.want)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					基准文本 = op.run()
				}
				b.StopTimer()
				if 基准文本 != want {
					b.Fatalf("得到 %d 字节，期望 %d 字节，内容不一致", len(基准文本), len(want))
				}
			})
		}
	}
}
