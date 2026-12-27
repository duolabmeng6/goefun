package prng_test

import (
	"math"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/prng"
)

// Benchmark随机区间 分别测量单个闭区间与一批 64 个递减宽度的排名，固定种子并检查结果边界。
func Benchmark随机区间(b *testing.B) {
	defer prng.Seed(0)
	for _, tc := range []struct {
		name   string
		lo, hi int
	}{
		{"普通", -20, 30}, {"整数幂", 0, 255}, {"宽区间", math.MinInt, 0}, {"全范围", math.MinInt, math.MaxInt},
	} {
		b.Run(tc.name, func(b *testing.B) {
			prng.Seed(12883)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if x := prng.Int(tc.lo, tc.hi); x < tc.lo || x > tc.hi {
					b.Fatal("结果越界")
				}
			}
		})
	}
	for _, tc := range []struct {
		name string
		size int
	}{
		{"常用排名", 131072}, {"宽区间排名", math.MaxInt/2 + 1024}, {"末批排名", 64},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var ranks prng.Ranks
			prng.Seed(91203)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ranks.Batch(tc.size, len(ranks))
			}
			b.StopTimer()
			for i, v := range ranks {
				if v < 0 || v >= tc.size-i {
					b.Fatal("排名越界")
				}
			}
		})
	}
}
