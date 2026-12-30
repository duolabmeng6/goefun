package translate_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate/aliyun"
	"github.com/duolabmeng6/goefun/v2/translate/aliyunweb"
	"github.com/duolabmeng6/goefun/v2/translate/bing"
	"github.com/duolabmeng6/goefun/v2/translate/deepl"
	"github.com/duolabmeng6/goefun/v2/translate/iciba"
	"github.com/duolabmeng6/goefun/v2/translate/openai"
	"github.com/duolabmeng6/goefun/v2/translate/sogou"
	"github.com/duolabmeng6/goefun/v2/translate/tencent"
)

// Test服务语言表属性 验证九个共享语言表的服务只在自动检测值上有区别，实例间可以独立修改。
func Test服务语言表属性(t *testing.T) {
	base := deepl.NewDeepL翻译("").E语言转转换键值
	for _, tc := range []struct {
		name  string
		codes map[string]string
		auto  string
	}{

		{"DeepL免费翻译", deepl.NewDeepL免费翻译().E语言转转换键值, ""},
		{"DeepL翻译", deepl.NewDeepL翻译("").E语言转转换键值, ""},
		{"OpenAI翻译", openai.NewOpenAI翻译("", "").E语言转转换键值, "auto"},
		{"必应免费翻译", bing.New必应免费翻译().E语言转转换键值, ""},
		{"搜狗免费翻译", sogou.New搜狗免费翻译().E语言转转换键值, ""},
		{"爱词霸免费翻译", iciba.New爱词霸免费翻译().E语言转转换键值, ""},
		{"腾讯翻译", tencent.New腾讯翻译("", "").E语言转转换键值, "auto"},
		{"阿里云免费翻译", aliyunweb.New阿里云免费翻译().E语言转转换键值, "auto"},
		{"阿里云翻译", aliyun.New阿里云翻译("", "").E语言转转换键值, "auto"},
	} {
		testcheck.Requiref(t, len(tc.codes) == len(base) && tc.codes["Auto"] == tc.auto, "%s 自动检测值不符", tc.name)
		for k, v := range base {
			if k != "Auto" && tc.codes[k] != v {
				t.Fatalf("%s 语言 %s", tc.name, k)
			}
		}
		delete(tc.codes, "English")
		testcheck.Requiref(t, base["English"] == "en", "%s 的修改影响了其他实例", tc.name)
	}
}
