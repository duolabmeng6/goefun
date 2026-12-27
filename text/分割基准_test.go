package text_test

import (
	"github.com/duolabmeng6/goefun/v2/text"
	"slices"
	"strings"
	"testing"
)

// Benchmark分割文本 比较非重叠分隔、密集候选与稀疏长行，同时核对结果及切片容量。
func Benchmark分割文本(b *testing.B) {
	for _, tc := range []struct {
		name, unit, sep string
		n               int
	}{
		{"短信", "甲=1||乙=2", "||", 1},
		{"单字节", "甲,乙,丙,丁,", ",", 1024},
		{"逐码点", "甲🌱\xff", "", 1024},
		{"短表", "计算机::办公用品::水杯::文具::", "::", 8},
		{"表格", "1||2||||3||", "||", 256},
		{"换行", "收货地址 342 号 | 单号 19988 | 西巷 19 号 | 送达\r\n", "\r\n", 1024},
		{"多行", "时间: 01:12:34\t操作人=林工\t操作码=10\r\n", "\r\n", 8192},
		{"长行", strings.Repeat("段", 4096) + "\r\n", "\r\n", 24},
		{"含空行", "\r\n\r\n很短\r\n", "\r\n", 512},
		{"中文标点", "杭州市，西湖区，雨，次日到达，", "，", 256},
		{"多字符", "甲乙<结束>乙甲<结束>", "<结束>", 64},
		{"长分隔串", "一" + strings.Repeat("分割", 17) + "二", strings.Repeat("分割", 17), 64},
		{"重复头", "aabaaaaaaabaabaaaaaab", "ab", 512},
		{"相同字节", "aaaaaaaaa", "aa", 512},
		{"交叠", "abababa", "aba", 512},
		{"缺失", "华北走向东南", "\r\n", 4096},
		{"仅首字节", ":::::::|:::-", ":+", 4096},
		{"仅尾字节", "1234\n", "\r\n", 4096},
		{"残缺编码", "\xff西\x80a\xf0\x81", "\x80a", 512},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := strings.Repeat(tc.unit, tc.n)
			want := strings.Split(s, tc.sep)
			var got []string
			for b.Loop() {
				got = text.E分割文本(s, tc.sep)
			}
			if !slices.Equal(got, want) || cap(got) != cap(want) || (got == nil) != (want == nil) {
				b.Fatalf("分割结果错误，得到 %d 项，期望 %d 项", len(got), len(want))
			}
		})
	}
}
