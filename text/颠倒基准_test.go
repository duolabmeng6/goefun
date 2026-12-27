package text_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark非重复颠倒 用固定种子生成无固定周期的长文本，对照逐码点逆序并单独记录内存开销。
func Benchmark非重复颠倒(b *testing.B) {
	for _, kind := range []string{"英文", "中文", "混排", "损坏"} {
		rng := rand.New(rand.NewSource(261227))
		var src strings.Builder
		for src.Len() < 192<<10 {
			r := rng.Intn(100)
			switch {
			case kind == "英文":
				src.WriteByte(byte(32 + rng.Intn(95)))
			case kind == "中文":
				src.WriteRune('一' + rune(rng.Intn(20800)))
			case kind == "损坏" && r < 15:
				src.WriteByte(byte(128 + rng.Intn(128)))
			case r < 55:
				src.WriteByte(byte(32 + rng.Intn(95)))
			case r < 85:
				src.WriteRune('一' + rune(rng.Intn(20800)))
			case r < 95:
				src.WriteRune('α' + rune(rng.Intn(24)))
			default:
				src.WriteRune('🌱' + rune(rng.Intn(96)))
			}
		}
		s := src.String()
		runes := []rune(s)
		for l, r := 0, len(runes)-1; l < r; l, r = l+1, r-1 {
			runes[l], runes[r] = runes[r], runes[l]
		}
		want := string(runes)
		b.Run(kind, func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			b.ReportAllocs()
			var got string
			for i := 0; i < b.N; i++ {
				got = text.E文本颠倒(s)
			}
			b.StopTimer()
			if got != want {
				b.Fatalf("输入 %d 字节，结果与逐码点逆序不一致", len(s))
			}
		})
	}
}
