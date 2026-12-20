package regex_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/regex"
)

var replacement string

// Benchmark正则替换 分别核对复用和重建后替换，结果对照标准库。
func Benchmark正则替换(b *testing.B) {
	for _, tt := range []struct{ name, pattern, text, format string }{
		{"短文本", `([A-Za-z]+)-(\d+)`, "订单 GO-4781，备注测试", "$1/$2"},
		{"未命中", `取件码=[0-9]{6}`, "今天暂无可取的订单", "已处理"},
		{"多条", `货号=(?P<id>[0-9]+)`, strings.Repeat("甲 货号=1789 乙\n", 32), "${id}"},
		{"空表达式", "", "Go语言", "-"},
	} {
		want := regexp.MustCompile(tt.pattern).ReplaceAllString(tt.text, tt.format)
		for _, name := range []string{"复用", "先建后替换"} {
			b.Run(name+"/"+tt.name, func(b *testing.B) {
				r, _ := regex.New正则表达式(tt.pattern, tt.text)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if name == "先建后替换" {
						r, _ = regex.New正则表达式(tt.pattern, tt.text)
					}
					replacement = r.E替换(tt.format)
					if replacement != want {
						b.Fatalf("得到 %q，预期 %q", replacement, want)
					}
				}
			})
		}
	}
}
