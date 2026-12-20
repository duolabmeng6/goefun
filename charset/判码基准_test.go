package charset_test

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/charset"
	"github.com/duolabmeng6/goefun/v2/encoding"
)

var benchmarkText string
var benchmarkCandidates []string

// Benchmark判码 测量首选编码、候选列表和自动转换的耗时，计时结束后核对最后一次结果与预先调用的结果是否一致。
func Benchmark判码(b *testing.B) {
	for _, tc := range []struct {
		name, unit string
		count      int
	}{
		{"小消息", "杭州到站 17:34。", 1}, {"ASCII", "12/23 response=ok\n", 16384},
		{"中文", "欢迎使用中文开发包", 12288}, {"混排", "青禾书店 2026/12/19 北门 🌱 trial Ω\n", 8192},
		{"GBK", "\xd6\xd0\xce\xc4\xb5\xc4\r\n", 20480}, {"繁体", "\xaa\xba\xa4\x40", 40960},
		{"日文", "\xa4\xce\xa4\xcf", 40960}, {"韩文", "\xc0\xcc\xbf\xf9", 40960},
		{"转义", "~{5DR;TZHKAKSPVPJG~}\n", 8192}, {"损坏", "坏\xff\x80", 32768},
	} {
		input := strings.Repeat(tc.unit, tc.count)
		data := []byte(input)
		wantEncoding := charset.Mostlike(data)
		wantCandidates := strings.Join(charset.Possible(data), ",")
		wantText := encoding.E文本编码转换(input, "", "utf-8")
		b.Run(tc.name, func(b *testing.B) {
			b.Run("首选", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					benchmarkText = charset.Mostlike(data)
				}
				b.StopTimer()
				if benchmarkText != wantEncoding {
					b.Fatal(benchmarkText, wantEncoding)
				}
			})
			b.Run("候选", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					benchmarkCandidates = charset.Possible(data)
				}
				b.StopTimer()
				if strings.Join(benchmarkCandidates, ",") != wantCandidates {
					b.Fatal(wantCandidates)
				}
			})
			b.Run("自动转换", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					benchmarkText = encoding.E文本编码转换(input, "", "utf-8")
				}
				b.StopTimer()
				if benchmarkText != wantText {
					b.Fatal(len(benchmarkText), len(wantText))
				}
			})
		})
	}
}
