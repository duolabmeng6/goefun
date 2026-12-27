package array_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/convert"
)

// Benchmark数组求和 保留各项转换、机器字回绕与读锁开销，计时后检查数组未被改动。
func Benchmark数组求和(b *testing.B) {
	for _, tc := range []struct {
		name string
		n    int
		gen  func(int) string
	}{
		{"空", 0, strconv.Itoa}, {"单项", 1, func(i int) string { return "-73" }},
		{"短整数", 16, strconv.Itoa}, {"整数", 4096, func(i int) string { return strconv.Itoa(i*131 - 95461) }},
		{"带空白", 4096, func(i int) string { return "\t +" + strconv.Itoa(i+77000) + "\u3000" }},
		{"金额", 4096, func(i int) string { return fmt.Sprintf("%d.%03d", i-1234, i%100) }},
		{"科学计数", 4096, func(i int) string { return fmt.Sprintf("%de-%d", i*161803, i%8) }},
		{"长整数", 4096, func(i int) string { return strconv.FormatInt(9135320648042235007+int64(i), 10) }},
		{"非数值", 4096, func(i int) string { return []string{"", "\xff", "未知", "001.2.3", "bad", "1e+"}[i%6] }},
		{"长尾", 256, func(i int) string { return "-" + strconv.Itoa(i) + "." + strings.Repeat("73", 512) }},
	} {
		src := make([]string, tc.n)
		want := 0
		for i := range src {
			src[i] = tc.gen(i)
			want += int(convert.E到整数(src[i]))
		}
		b.Run(tc.name, func(b *testing.B) {
			a := array.NewStrArrayFromCopy(src, true)
			b.ReportAllocs()
			got := 0
			for b.Loop() {
				got = a.Sum()
			}
			if got != want || !slices.Equal(a.Array, src) {
				b.Fatalf("求和得到 %d，期望 %d 或改写了输入", got, want)
			}
		})
	}
}
