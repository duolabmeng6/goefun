package translate_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/aliyun"
	"github.com/duolabmeng6/goefun/v2/translate/aliyunweb"
	"github.com/duolabmeng6/goefun/v2/translate/baidu"
	"github.com/duolabmeng6/goefun/v2/translate/bing"
	"github.com/duolabmeng6/goefun/v2/translate/caiyun"
	"github.com/duolabmeng6/goefun/v2/translate/deepl"
	"github.com/duolabmeng6/goefun/v2/translate/iciba"
	"github.com/duolabmeng6/goefun/v2/translate/openai"
	"github.com/duolabmeng6/goefun/v2/translate/sogou"
	"github.com/duolabmeng6/goefun/v2/translate/system"
	"github.com/duolabmeng6/goefun/v2/translate/tencent"
	"github.com/duolabmeng6/goefun/v2/translate/volcengine"
	"github.com/duolabmeng6/goefun/v2/translate/youdao"
)

// Test翻译迁移属性 从外部包逐个使用十四个构造函数和三个具体类型，验证可注册、替换和移除，无需真实凭据。
func Test翻译迁移属性(t *testing.T) {
	var free *deepl.DeepL免费翻译 = deepl.NewDeepL免费翻译()
	var pro *deepl.DeepL翻译 = deepl.NewDeepL翻译("")
	var prompt *openai.OpenAI翻译 = openai.NewOpenAI翻译("", "")
	services := []translate.E翻译模块{
		free, pro, prompt,
		caiyun.New彩云小译(""),
		bing.New必应免费翻译(),
		sogou.New搜狗免费翻译(),
		youdao.New有道翻译("", ""),
		volcengine.New火山翻译("", ""),
		iciba.New爱词霸免费翻译(),
		baidu.New百度翻译("", ""),
		system.New系统翻译(),
		tencent.New腾讯翻译("", ""),
		aliyunweb.New阿里云免费翻译(),
		aliyun.New阿里云翻译("", ""),
	}
	reg := translate.New翻译()
	for i, svc := range services {
		reg.E注册服务("当前", svc)
		if reg.E取翻译模块("当前") != svc || len(reg.E列出翻译模块和初始化参数()) != 1 {
			t.Fatalf("第 %d 项无法替换或取回", i+1)
		}
	}
	reg.E注册服务("当前", nil)
	testcheck.Requiref(t, !reg.E模块是否存在("当前"), "移除后仍可取回")
}
