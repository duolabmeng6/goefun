package pinyin_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/pinyin"
)

// Benchmark书目首字 核对短书名与合订目录。两种输入都只取第一个码点的全部读音。
func Benchmark书目首字(b *testing.B) {
	tool := pinyin.E拼音处理类{}
	for _, row := range []struct {
		name, s string
		tones   bool
		want    []string
	}{
		{"单字", "中", false, []string{"zhong", "zhong"}},
		{"带调书名", "中国古籍", true, []string{"zhōng", "zhòng"}},
		{"拼音字母", "A-620 简明手册", false, []string{}},
		{"空书名", "", false, []string{}},
		{"短摘要", "中" + strings.Repeat("文献目录", 40), false, []string{"zhong", "zhong"}},
		{"多页目录", "中" + strings.Repeat("文献目录", 4096), true, []string{"zhōng", "zhòng"}},
		{"外文目录", "A" + strings.Repeat("Title\n", 8192), false, []string{}},
	} {
		b.Run(row.name, func(b *testing.B) {
			var got []string
			for b.Loop() {
				got = tool.E取所有发音(row.s, row.tones)
			}
			if got == nil || !slices.Equal(got, row.want) {
				b.Fatal(got)
			}
		})
	}
}
