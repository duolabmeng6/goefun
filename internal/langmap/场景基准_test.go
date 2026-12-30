package langmap_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/baidu"
	"github.com/duolabmeng6/goefun/v2/translate/volcengine"
)

// Benchmark翻译配置 分开测量新建服务配置和重复查询一对源语言与目标语言。
func Benchmark翻译配置(b *testing.B) {
	for _, tc := range []struct {
		name        string
		get         func() map[string]string
		size        int
		traditional string
	}{
		{"通用", func() map[string]string { return langmap.Codes("auto") }, 216, "zh-tw"},
		{"百度", func() map[string]string { return baidu.New百度翻译("", "").E语言转转换键值 }, 50, "cht"},
		{"火山", func() map[string]string { return volcengine.New火山翻译("", "").E语言转转换键值 }, 50, "zh-Hant"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var m map[string]string
			for b.Loop() {
				m = tc.get()
			}
			if len(m) != tc.size || m["Traditional Chinese"] != tc.traditional || m["Auto"] != "auto" {
				b.Fatal("语言表不完整")
			}
		})
	}
	b.Run("下拉选项", func(b *testing.B) {
		list := translate.New语言列表()
		var options []translate.E语言列表数据
		for b.Loop() {
			options = list.E取全部名称对照数组()
		}
		if len(options) != len(list.E语言数组) || options[0].Value != "auto" || options[0].Name != "🌐自动检测" {
			b.Fatal("选项错误")
		}
	})
	codes := langmap.Codes("")
	for _, tc := range []struct{ name, from, to, left, right string }{
		{"常用", "zh_CN", "en_US", "zh", "en"},
		{"自动", "auto", "zh_TW", "", "zh-tw"},
		{"未收录", "test_XX", "test_YY", "test_XX", "test_YY"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var from, to string
			for b.Loop() {
				from, to = langmap.Pair(tc.from, tc.to, codes)
			}
			if from != tc.left || to != tc.right {
				b.Fatalf("转换得到 %q 和 %q", from, to)
			}
		})
	}
}
