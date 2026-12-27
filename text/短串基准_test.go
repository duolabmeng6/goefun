package text_test

import (
	"github.com/duolabmeng6/goefun/v2/text"
	"strings"
	"testing"
)

// Benchmark短串替换 分别测量连续、稀疏和受限的等长替换，计时后核对逐个位置匹配的结果。
func Benchmark短串替换(b *testing.B) {
	rows := strings.Repeat("Go go gO GO\n", 4096)
	for _, tc := range []struct {
		name, s, old, next string
		n                  int
		sensitive          bool
	}{
		{"单字节", strings.Repeat("xXy", 16384), "X", "*", -1, false},
		{"相邻", strings.Repeat("GogoGO", 8192), "go", "ok", -1, false},
		{"重叠", strings.Repeat("aaa", 16384), "aa", "--", -1, true},
		{"行尾", strings.Repeat("两行\r\n", 6144), "\r\n", "  ", -1, true},
		{"仅前两次", rows, "go", "$1", 2, false},
		{"一千次", rows, "go", "$1", 1000, false},
		{"稀疏", strings.Repeat("gO"+strings.Repeat("-", 4094), 12), "go", "--", -1, false},
		{"单次命中", "GO" + strings.Repeat("-", 49150), "go", "--", -1, false},
		{"首尾混排", "go GO " + strings.Repeat("-", 49140) + "go GO ", "go", "--", -1, false},
		{"交替误命中", strings.Repeat("ooGo", 12288), "go", "go", -1, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			want := 替换参考(tc.s, tc.old, tc.next, 1, tc.n, tc.sensitive)
			b.SetBytes(int64(len(tc.s)))
			b.ReportAllocs()
			var got string
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got = text.E子文本替换(tc.s, tc.old, tc.next, 1, tc.n, tc.sensitive)
			}
			b.StopTimer()
			if got != want {
				b.Fatal("与逐位置参考不符")
			}
		})
	}
}
