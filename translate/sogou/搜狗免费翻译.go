package sogou

import (
	"net/url"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	gotext "github.com/duolabmeng6/goefun/v3/text"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E搜狗免费翻译 保存搜狗免费翻译所需的设置及语言映射。
type E搜狗免费翻译 struct {
	E语言转转换键值 map[string]string
}

// New搜狗免费翻译 创建搜狗网页翻译实例并准备语言映射，构造时不发请求。
func New搜狗免费翻译() *E搜狗免费翻译 {
	return &E搜狗免费翻译{
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E搜狗免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// E翻译 对文本和语言代码进行 URL 转义并取响应中的 dit 字段。请求失败返回错误，响应格式变化可能得到空串。
func (b *E搜狗免费翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	query := url.Values{
		"keyword":   {text},
		"transfrom": {from},
		"transto":   {to},
		"model":     {"general"},
	}

	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Get("https://fanyi.sogou.com/text?" + query.Encode())
	if err2 != nil {
		return "", err2
	}

	翻译结果 := gotext.StrCut(返回文本, `"dit":"$"`)

	return 翻译结果, nil
}
