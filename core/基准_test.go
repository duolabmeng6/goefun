package core_test

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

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
		runes := []rune(s)
		n := len(runes)
		b.Run(tc.name, func(b *testing.B) {
			for _, op := range []struct {
				name string
				run  func()
				text string
				num  int
			}{
				{"左取8", func() { 基准文本 = core.E取文本左边(s, 8) }, string(runes[:8]), 0},
				{"右取8", func() { 基准文本 = core.E取文本右边(s, 8) }, string(runes[n-8:]), 0},
				{"偏移4取8", func() { 基准文本 = core.E取文本中间(s, 4, 8) }, string(runes[4:12]), 0},
				{"寻找开头", func() { 基准整数 = core.E寻找文本(s, s[:3], 1, false) }, "", 1},
				{"寻找末尾", func() { 基准整数 = core.E寻找文本(s, "END", 1, false) }, "", n - 2},
				{"倒找末尾", func() { 基准整数 = core.E倒找文本(s, "END", 0, false) }, "", n - 3},
				{"寻找缺失", func() { 基准整数 = core.E寻找文本(s, "xyz", 1, false) }, "", -1},
				{"取长度", func() { 基准整数 = int(core.E取文本长度(s)) }, "", n},
			} {
				b.Run(op.name, func(b *testing.B) {
					基准文本, 基准整数 = "", 0
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						op.run()
					}
					b.StopTimer()
					if 基准文本 != op.text || 基准整数 != op.num {
						b.Fatalf("得到 %q 和 %d，期望 %q 和 %d", 基准文本, 基准整数, op.text, op.num)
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
		b.StopTimer()
		if 基准整数 != -1 {
			b.Fatal("错误匹配了不存在的前缀")
		}
	})
	for _, n := range []int{8, 4096} {
		b.Run(fmt.Sprintf("取空白%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				基准文本 = core.E取空白文本(n)
			}
			b.StopTimer()
			if 基准文本 != strings.Repeat(" ", n) {
				b.Fatalf("空格数应为 %d", n)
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
			b.StopTimer()
			if core.E取读写位置(h) != len(data) || !core.E移到文件首(h) {
				b.Fatal("读完后位置错误或回绕失败")
			}
			for j := 0; j < tc.count; j++ {
				if core.E读入一行(h) != tc.line {
					b.Fatalf("第 %d 行内容不符", j+1)
				}
			}
		})
	}
}

// 长文样本 使用固定种子生成相同的六种输入，供计数、查找和截取共用。
func 长文样本() []struct{ name, s string } {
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
	return []struct{ name, s string }{
		{"随机汉字", chinese.String()}, {"中外文混排", mixed.String()}, {"英文字符", ascii.String()},
		{"带编号日志", records.String()}, {"末段改变", prefix + "不同的内容" + prefix[:256]},
		{"不完整编码", mixed.String()[:1033] + "\xff\xc0" + mixed.String()[1033:]},
	}
}

// Benchmark文本对照 采用固定种子的非周期文本与接近周期的文本，单列报告，避免把重复段的收益外推到一般输入。
func Benchmark文本对照(b *testing.B) {
	for _, tc := range 长文样本() {
		s := tc.s + "END"
		n := utf8.RuneCountInString(s)
		b.Run(tc.name, func(b *testing.B) {
			b.Run("取长度", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					基准整数 = int(core.E取文本长度(s))
				}
				b.StopTimer()
				if 基准整数 != n {
					b.Fatalf("得到 %d 个码点，期望 %d", 基准整数, n)
				}
			})
			b.Run("寻找末尾", func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					基准整数 = core.E寻找文本(s, "END", 1, false)
				}
				b.StopTimer()
				if 基准整数 != n-2 {
					b.Fatalf("得到位置 %d，期望 %d", 基准整数, n-2)
				}
			})
		})
	}
}

// Benchmark长文截取 逐次核对十二个码点。比较开头和靠后的位置，另测读完整个文件后截取后段的总耗时。
func Benchmark长文截取(b *testing.B) {
	for _, tc := range 长文样本() {
		b.Run(tc.name, func(b *testing.B) {
			s := tc.s
			path := filepath.Join(b.TempDir(), "原文.txt")
			if err := os.WriteFile(path, []byte(s), 0600); err != nil {
				b.Fatal(err)
			}
			r := []rune(s)
			late := len(r) * 7 / 8
			for _, pos := range []struct {
				name     string
				start    int
				fromFile bool
			}{
				{"开头", 4, false},
				{"后段", late, false},
				{"读文件后截取", late, true},
			} {
				want := string(r[pos.start : pos.start+12])
				b.Run(pos.name, func(b *testing.B) {
					for i := 0; i < b.N; i++ {
						data := s
						if pos.fromFile {
							data = core.E读入文本(path)
						}
						if got := core.E取文本中间(data, int64(pos.start), 12); got != want {
							b.Fatalf("位置 %d 得到 %q，期望 %q", pos.start, got, want)
						}
					}
				})
			}
		})
	}
}
