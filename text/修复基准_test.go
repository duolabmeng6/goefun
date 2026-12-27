package text_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark文本修复 用固定种子生成无周期的正常、稀疏损坏和密集损坏文本，检查每个损坏字节都单独替换。
func Benchmark文本修复(b *testing.B) {
	const size = 128 << 10
	letters := []rune("ABb9药品🏠🌏航班a�")
	for _, tc := range []struct {
		name string
		span int
	}{{"有效", 0}, {"单处", size}, {"分散", 512}, {"频繁", 8}, {"杂乱", 2}, {"连续", 1}} {
		src := rand.New(rand.NewSource(732))
		var buf strings.Builder
		buf.WriteString("单号")
		for buf.Len() < size {
			buf.WriteRune(letters[src.Intn(len(letters))])
		}
		data := []byte(buf.String())
		if tc.span > 0 {
			for i := 6; i < len(data); i += tc.span {
				data[i+src.Intn(min(len(data)-i, tc.span))] = byte(0xf5 + src.Intn(11))
			}
		}
		s := string(data)
		want := string([]rune(s))
		b.Run(tc.name, func(b *testing.B) {
			var got string
			for b.Loop() {
				got = text.E文本首字母改大写(s)
			}
			if got != want {
				b.Fatalf("修复结果不一致，得到 %d 字节，期望 %d 字节", len(got), len(want))
			}
		})
	}
}
