package core_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
)

// Benchmark长文校验 在六份长文本上测量码点计数、删除首字、首字母改大写和覆盖两个码点的耗时。
func Benchmark长文校验(b *testing.B) {
	for _, tc := range 长文样本() {
		s := tc.s
		r := []rune(s)
		mid := len(r) / 2
		b.Run(tc.name+"/取长度", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				基准整数 = int(core.E取文本长度(s))
			}
			b.StopTimer()
			if 基准整数 != len(r) {
				b.Fatalf("得到 %d 个码点，期望 %d", 基准整数, len(r))
			}
		})
		for _, op := range []string{"删首字", "首字母", "覆盖两字"} {
			b.Run(tc.name+"/"+op, func(b *testing.B) {
				src := append([]rune(nil), r...)
				var run func() string
				switch op {
				case "删首字":
					src = src[1:]
					run = func() string { return core.E文本删左边(s, 1) }
				case "首字母":
					if src[0] >= 'a' && src[0] <= 'z' {
						src[0] -= 'a' - 'A'
					}
					run = func() string { return core.E文本首字母改大写(s) }
				case "覆盖两字":
					src[mid], src[mid+1] = '春', '🌱'
					run = func() string { return core.E文本替换(s, mid, 2, "春🌱") }
				}
				want := string(src)
				var got string
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					got = run()
				}
				b.StopTimer()
				if got != want {
					b.Fatalf("得到 %d 字节，与期望的 %d 字节内容不同", len(got), len(want))
				}
			})
		}
	}
}
