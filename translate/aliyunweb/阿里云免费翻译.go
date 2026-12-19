package aliyunweb

import (
	"html"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E阿里云免费翻译 保存阿里云免费翻译所需的设置及语言映射。
type E阿里云免费翻译 struct {
	E语言转转换键值 map[string]string
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E阿里云免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// New阿里云免费翻译 创建阿里网页翻译实例并初始化区域映射，无需传入凭据。
func New阿里云免费翻译() *E阿里云免费翻译 {
	return &E阿里云免费翻译{
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E翻译 对输入文本进行 URL 转义，提取响应中的译文并还原 HTML 实体。请求失败时返回错误。此网页接口不携带预设会话。
func (b *E阿里云免费翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	text = url.QueryEscape(text)

	eh := translatehttp.NewClient()
	urlx := "https://translate.alibaba.com/api/translate/text?domain=general&query={欲翻译文本}&srcLang={源语言}&tgtLang={目标语言}"
	urlx = strings.Replace(urlx, "{欲翻译文本}", text, -1)
	urlx = strings.Replace(urlx, "{源语言}", from, -1)
	urlx = strings.Replace(urlx, "{目标语言}", to, -1)

	headers := map[string]string{
		"Host":            "translate.alibaba.com",
		"accept":          "*/*",
		"origin":          "https://translate.alibaba.com",
		"user-agent":      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36",
		"accept-language": "zh-Hans-CN;q=1, en-CN;q=0.9",
		"referer":         "https://translate.alibaba.com/",
	}

	返回文本, err2 := eh.Get(urlx, headers)
	if err2 != nil {
		return "", err2
	}

	翻译结果 := jsondoc.Json解析文本(返回文本, "data.translateText")
	翻译结果 = html.UnescapeString(翻译结果)

	return 翻译结果, nil
}
