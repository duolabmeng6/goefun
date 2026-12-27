package text_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/text"
)

// Benchmark特殊子串查找 对照替代字符、损坏字节和变宽大小写。分别测量查找成功和失败时的分配。
func Benchmark特殊子串查找(b *testing.B) {
	head := strings.Repeat("青山日记 2026\n", 4096)
	for _, tc := range []struct {
		name, s, sub string
		fold         bool
	}{
		{"无替代字符", head, "�", false},
		{"损坏匹配替代字符", head + "\xff尾", "�", false},
		{"替代字符匹配损坏", head + "�尾", "\x80", false},
		{"残缺结尾", head + "\xf0\x9f", "\xe4\xb8", false},
		{"转小写后匹配", head + "İK", "ik", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			want, _ := 搜索参考(tc.s, tc.sub, 1, tc.fold)
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.s)))
			var got int
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got = text.E寻找文本(tc.s, tc.sub, 1, tc.fold)
			}
			b.StopTimer()
			if got != want {
				b.Fatalf("得到 %d，期望 %d", got, want)
			}
		})
	}
}

// Benchmark查找串 核对同一片段的正向和反向位置，覆盖汉字、拉丁字母、替代字符及损坏输入。
func Benchmark查找串(b *testing.B) {
	for _, tc := range []struct{ name, sub string }{
		{"单字节", ":"}, {"短英文", "ID-7"}, {"长英文", "transaction_id="}, {"汉字", "药"},
		{"两字", "标号"}, {"三字", "快递单"}, {"中文键", "商品名="}, {"混合键", "总计Δ=β"}, {"四字节", "🌱🌿🌷"},
		{"替代字符", "�"}, {"损坏", "\xff\xf0"}, {"大段英文", strings.Repeat("Code", 1024)}, {"大段混排", strings.Repeat("档案-甲/", 512)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			const before = "收据 7701 | 四号仓库 | "
			s := before + tc.sub + " | 2026"
			i := utf8.RuneCountInString(before)
			var f, r int
			for b.Loop() {
				f = text.E寻找文本(s, tc.sub, 1, false)
				r = text.E倒找文本(s, tc.sub, 0, false)
			}
			if f != i+1 || r != i {
				b.Fatalf("位置改变 %d/%d", f, r)
			}
		})
	}
}
