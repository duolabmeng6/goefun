package core_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/core"
)

// 保存结果以避免编译器消去基准中的调用。
var (
	基准文本 string
	基准整数 int
)

// Benchmark核心文本 固定输出长度，分别测试短中文、长中文、长英文和重复前缀。
func Benchmark核心文本(b *testing.B) {
	for _, tc := range []struct{ name, s string }{
		{"短信", "【西湖店】取件码 0123，今天有效。"},
		{"长中文", strings.Repeat("西湖春色🌱Go", 16384)},
		{"长英文", strings.Repeat("The quick brown fox. ", 16384)},
	} {
		s := tc.s + "END"
		b.Run(tc.name, func(b *testing.B) {
			for _, op := range []struct {
				name string
				run  func()
			}{
				{"左取8", func() { 基准文本 = core.E取文本左边(s, 8) }},
				{"右取8", func() { 基准文本 = core.E取文本右边(s, 8) }},
				{"偏移4取8", func() { 基准文本 = core.E取文本中间(s, 4, 8) }},
				{"寻找开头", func() { 基准整数 = core.E寻找文本(s, s[:3], 1, false) }},
				{"寻找末尾", func() { 基准整数 = core.E寻找文本(s, "END", 1, false) }},
				{"倒找末尾", func() { 基准整数 = core.E倒找文本(s, "END", 0, false) }},
				{"寻找缺失", func() { 基准整数 = core.E寻找文本(s, "xyz", 1, false) }},
				{"取长度", func() { 基准整数 = int(core.E取文本长度(s)) }},
			} {
				b.Run(op.name, func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						op.run()
					}
				})
			}
		})
	}
	b.Run("重复前缀", func(b *testing.B) {
		s := strings.Repeat("a", 32768)
		needle := strings.Repeat("a", 127) + "b"
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			基准整数 = core.E寻找文本(s, needle, 1, false)
		}
	})
	for _, n := range []int{8, 4096} {
		b.Run(fmt.Sprintf("取空白%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				基准文本 = core.E取空白文本(n)
			}
		})
	}
}

// Benchmark核心读行 复用同一内存文件。每轮从头读取全部行，计入定位、读取和内容长度检查。
func Benchmark核心读行(b *testing.B) {
	for _, tc := range []struct {
		name  string
		line  string
		count int
	}{
		{"一条短行", "中文abc", 1},
		{"千条短行", "中文abc", 1024},
		{"一条长行", strings.Repeat("中文ab", 32768), 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			data := strings.Repeat(tc.line+"\r\n", tc.count)
			h := core.E打开内存文件()
			defer core.E关闭文件(h)
			if !core.E写出文本(h, data) {
				b.Fatal("初始化内存文件失败")
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if !core.E移到文件首(h) {
					b.Fatal("定位失败")
				}
				for j := 0; j < tc.count; j++ {
					if len(core.E读入一行(h)) != len(tc.line) {
						b.Fatal("行长度不符")
					}
				}
			}
		})
	}
}

// Benchmark文本对照 采用固定种子的非周期文本与接近周期的文本，单列报告，避免把重复段的收益外推到一般输入。
func Benchmark文本对照(b *testing.B) {
	rng := rand.New(rand.NewSource(517))
	var chinese, mixed, ascii, records strings.Builder
	for i := 0; i < 96*1024; i++ {
		r := rune(0x4e00 + rng.Intn(20000))
		chinese.WriteRune(r)
		switch v := rng.Intn(10); v {
		case 0:
			mixed.WriteRune(0x1f300 + rune(rng.Intn(512)))
		case 1, 2:
			mixed.WriteByte(byte('0' + rng.Intn(10)))
		case 3:
			mixed.WriteRune(0x3b1 + rune(rng.Intn(24)))
		default:
			mixed.WriteRune(r)
		}
		for j := 0; j < 3; j++ {
			ascii.WriteByte(byte('a' + rng.Intn(26)))
		}
		if i%12 == 0 {
			fmt.Fprintf(&records, "记录 #%06d 商品 %c 余量 %d\n", i, r, rng.Intn(100000))
		}
	}
	prefix := strings.Repeat("同一条消息🌳", 16384)
	for _, tc := range []struct{ name, s string }{
		{"随机汉字", chinese.String()}, {"中外文混排", mixed.String()}, {"英文字符", ascii.String()},
		{"带编号日志", records.String()}, {"末段改变", prefix + "不同的内容" + prefix[:256]},
		{"不完整编码", mixed.String()[:1033] + "\xff\xc0" + mixed.String()[1033:]},
	} {
		s := tc.s + "END"
		b.Run(tc.name, func(b *testing.B) {
			b.Run("取长度", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					基准整数 = int(core.E取文本长度(s))
				}
			})
			b.Run("寻找末尾", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					基准整数 = core.E寻找文本(s, "END", 1, false)
				}
			})
		})
	}
}
