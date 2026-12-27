package text_test

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Test删空码点范围 逐个核对 Unicode 空白以及损坏字节恰好在删除后组成合法码点的情况。
func Test删空码点范围(t *testing.T) {
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if !unicode.IsSpace(r) {
			continue
		}
		s := "甲" + string(r) + "乙"
		if got := text.E删全部空(s); got != "甲乙" {
			t.Fatalf("未删除 %U，得到 %q", r, got)
		}
	}
	for _, s := range []string{"\xc2 \x85", "a\x80\u3000\xe3\xff", "\xe1\x9a \x80", "a" + strings.Repeat(" \t", 16000) + "b", strings.Repeat("甲\u2002乙 \n", 16000)} {
		if got, want := text.E删全部空(s), strings.Join(strings.Fields(s), ""); got != want {
			t.Fatalf("输入 %d 字节，结果长度 %d，期望 %d 且内容相同", len(s), len(got), len(want))
		}
	}
}

// Test删空长段 检查保留内容稀疏和密集时的扫描边界，覆盖输出中重新组合成空白的字节。
func Test删空长段(t *testing.T) {
	for _, n := range []int{4095, 4096, 4097, 8192, 32768} {
		for _, k := range []int{1, n/8 - 1, n / 8, n/8 + 1, n} {
			s := "  " + strings.Repeat("X", k) + " \xc2 \x85" + strings.Repeat("\t", n) + "甲" + strings.Repeat(" \u3000乙", n/4) + "丙 \r\n"
			if got, want := text.E删全部空(s), strings.Join(strings.Fields(s), ""); got != want {
				t.Fatalf("空白长度 %d 前缀长度 %d 得到 %d 字节，期望 %d 字节且内容相同", n, k, len(got), len(want))
			}
		}
	}
}

// Fuzz删除空白 用标准库分词再拼接的结果验证原始字节顺序及 Unicode 空白处理。
func Fuzz删除空白(f *testing.F) {
	f.Add(" A\x00\xe1\x9a \x80 \u3000\r\n 甲\xff ")
	f.Add("\xc2 \x85")
	f.Add("a b" + strings.Repeat("\t", 8192) + "c")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 1<<16 {
			return
		}
		if got, want := text.E删全部空(s), strings.Join(strings.Fields(s), ""); got != want {
			t.Fatalf("删除 %q 的空白得到 %q，期望 %q", s, got, want)
		}
	})
}

// Benchmark删除空白 区分短句、连续空白、少量内容、无空白和混合编码。
func Benchmark删除空白(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"短句", "  西湖门店 A12  手机尾号 1702 \n"},
		{"短英文", "  go is   fast "},
		{"短汉字", "西湖门店欢迎您"},
		{"连续空格", strings.Repeat(" \n\t\r ", 16384)},
		{"少量内容", "A" + strings.Repeat("\u2002\t", 32768) + "乙"},
		{"零星多段", "甲 a" + strings.Repeat("  ", 32768) + "乙" + strings.Repeat("\t", 65536) + "丙"},
		{"长单词", "甲 " + strings.Repeat("乙", 32768)},
		{"长英文", strings.Repeat("A quiet morning by the lake. ", 4096)},
		{"长汉字", strings.Repeat("连续汉字测试", 8192)},
		{"长数字", strings.Repeat("193478654", 16384)},
		{"混排", strings.Repeat("  订单\tA03  \u3000300 件\u00a0\n", 8192)},
		{"损坏", strings.Repeat("a\xe3\x80 \xff\t🌳\x85", 4096)},
	} {
		want := strings.Join(strings.Fields(tc.s), "")
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var got string
			for b.Loop() {
				got = text.E删全部空(tc.s)
			}
			if got != want {
				b.Fatal("删除空白结果不符")
			}
		})
	}
}
