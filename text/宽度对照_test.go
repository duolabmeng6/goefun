package text_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/text"
)

// 逐字转换宽度 直接对照每个码点的范围和标准库的损坏字节处理。
func 逐字转换宽度(s string, wide bool) string {
	return strings.Map(func(r rune) rune {
		if wide {
			if r == ' ' {
				return '　'
			}
			if r >= '!' && r <= '~' {
				return r + 0xFEE0
			}
		} else {
			if r == '　' {
				return ' '
			}
			if r >= 0xFF00 && r <= 0xFF5E {
				return r - 0xFEE0
			}
		}
		return r
	}, s)
}

// Test宽度相邻字节 穷举任意两个字节与空格、全角字符、合法替换字符和截断编码相邻的情况。
func Test宽度相邻字节(t *testing.T) {
	for i := 0; i <= 65535; i++ {
		s := " A　Ａ\uff00\ufffd\xe3" + string([]byte{byte(i >> 8), byte(i)}) + "\xbf ～\xef\xbd"
		if got, want := text.E到全角(s), 逐字转换宽度(s, true); got != want {
			t.Fatalf("相邻字节 %04x 全角得到 %q，期望 %q", i, got, want)
		}
		if got, want := text.E到半角(s), 逐字转换宽度(s, false); got != want {
			t.Fatalf("相邻字节 %04x 半角得到 %q，期望 %q", i, got, want)
		}
	}
}

// Fuzz转换宽度 核对任意字节在两种转换方向上的处理，特别检查残缺的三字节编码。
func Fuzz转换宽度(f *testing.F) {
	f.Add(" !!\xe3 　 ﹡ Ｆ１\uff00\xff\x80Ａ\xe2\x82")
	f.Add("🌱Hello, 世界！")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1<<16 {
			return
		}
		if got, want := text.E到全角(s), 逐字转换宽度(s, true); got != want {
			t.Fatalf("输入 %q 得到 %q，期望全角 %q", s, got, want)
		}
		if got, want := text.E到半角(s), 逐字转换宽度(s, false); got != want {
			t.Fatalf("输入 %q 得到 %q，期望半角 %q", s, got, want)
		}
	})
}

// Benchmark转换宽度 对照两种方向的短句、大段文本、无变更输入与损坏的 UTF-8。
func Benchmark转换宽度(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"短句", "取件码 A23，门店 １ 号"},
		{"短英文", "hello world!"},
		{"短汉字", "商家订单"},
		{"长英文", strings.Repeat(" 12A.A/qty=10 ", 4096)},
		{"长汉字", strings.Repeat("需要处理的订单", 4096)},
		{"长假名", strings.Repeat("きょうのしごとｶﾀｶﾅ", 2048)},
		{"宽标点", strings.Repeat("价格￥５０、提示：１１：００ ﹡ 日　", 1843)},
		{"全角", strings.Repeat("ＩＤ　０３５８，金额：１３．２０元", 2048)},
		{"混排", strings.Repeat("商品 ID　A03 占比 ２０％ 总价 38.2 元\r\n", 2048)},
		{"损坏", strings.Repeat("号A\xe3\x80 \xff\tＡ🌳\x85", 4096)},
	} {
		for _, op := range []struct {
			name string
			wide bool
			call func(string) string
		}{{"全角", true, text.E到全角}, {"半角", false, text.E到半角}} {
			want := 逐字转换宽度(tc.s, op.wide)
			b.Run(op.name+"/"+tc.name, func(b *testing.B) {
				b.ReportAllocs()
				var got string
				for b.Loop() {
					got = op.call(tc.s)
				}
				if got != want {
					b.Fatal("宽度转换结果不符")
				}
			})
		}
	}
}
