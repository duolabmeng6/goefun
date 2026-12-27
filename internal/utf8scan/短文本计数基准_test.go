package utf8scan

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Benchmark短文本计数 核对短码、汉字、混排和损坏字节，涵盖一组完整向量前后的长度。
func Benchmark短文本计数(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"空", ""}, {"短码", "A2B0"}, {"取件", "5678456123"}, {"日期", "12月19日"},
		{"商品", "商品编号：EF004-101"}, {"短中文", "杭州天气晴🌱"},
		{"英文短句", "Go is an open source programming language."},
		{"汉字短句", "这是一条含有中文标点、数字123的短消息。"},
		{"损坏", "\xff\xe0\x9f\x80A\x80\xc0\xff甲乙丙🌳\xff"},
		{"英文63", strings.Repeat("a", 63)}, {"英文64", strings.Repeat("a", 64)}, {"英文65", strings.Repeat("a", 65)},
		{"混排", strings.Repeat("甲🌱aβ", 6)},
	} {
		want := utf8.RuneCountInString(tc.s)
		b.Run(tc.name, func(b *testing.B) {
			var got int
			for b.Loop() {
				got = Count(tc.s)
			}
			if got != want {
				b.Fatal("码点计数错误")
			}
		})
	}
}
