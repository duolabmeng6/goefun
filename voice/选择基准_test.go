package voice_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
	"github.com/duolabmeng6/goefun/v2/voice/minimax"
)

// Benchmark选择音色 分别测打开列表、切换语言和按稳定 ID 找回音色。首次加载另用新进程复核。
func Benchmark选择音色(b *testing.B) {
	for _, tc := range []struct {
		name  string
		langs []string
		n     int
	}{
		{"全部", nil, 327},
		{"普通话", []string{"中文 (普通话)"}, 58},
		{"粤语", []string{"中文 (粤语)"}, 6},
		{"双语", []string{"英文", "中文 (普通话)", "英文"}, 74},
		{"未收录", []string{"日语"}, 0},
	} {
		b.Run("清单/"+tc.name, func(b *testing.B) {
			var list []voice.Voice
			for b.Loop() {
				list = minimax.Voices(tc.langs...)
			}
			if len(list) != tc.n || tc.n == 0 && list != nil {
				b.Fatal(len(list))
			}
		})
	}
	b.Run("MiniMax", func(b *testing.B) {
		核对音色(b, minimax.Voices(), func(v voice.Voice) string { return v.ID }, minimax.LookupVoice)
	})
	b.Run("CosyVoice", func(b *testing.B) {
		核对音色(b, cosyvoice.Voices(), func(v cosyvoice.Spec) string { return v.ID }, cosyvoice.LookupVoice)
	})
}

// 核对音色 分别检查单项和整份清单，比较包括能力标记在内的全部字段。
func 核对音色[T comparable](b *testing.B, list []T, id func(T) string, find func(string) (T, bool)) {
	for _, tc := range []struct {
		name string
		i    int
	}{{"首项", 0}, {"中间", len(list) / 2}, {"末项", len(list) - 1}, {"未收录", -1}} {
		b.Run(tc.name, func(b *testing.B) {
			key := "未收录"
			var got, want T
			if tc.i >= 0 {
				want = list[tc.i]
				key = id(want)
			}
			var ok bool
			for b.Loop() {
				got, ok = find(key)
			}
			if ok != (tc.i >= 0) || got != want {
				b.Fatal(got, ok)
			}
		})
	}
	b.Run("逐项找回", func(b *testing.B) {
		for b.Loop() {
			for _, item := range list {
				if v, ok := find(id(item)); !ok || v != item {
					b.Fatal(v, ok)
				}
			}
		}
	})
}
