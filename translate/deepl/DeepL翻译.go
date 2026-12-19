package deepl

import (
	"strings"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// DeepL翻译 保存DeepL翻译所需的设置及语言映射。
type DeepL翻译 struct {
	E语言转转换键值 map[string]string
	AuthKey  string
}

// NewDeepL翻译 保存 AuthKey 和语言映射，创建时不发请求。
func NewDeepL翻译(AuthKey string) *DeepL翻译 {
	return &DeepL翻译{
		AuthKey:  AuthKey,
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *DeepL翻译) E取初始化参数() []string {
	return []string{"AuthKey"}
}

// E翻译 将区域标识映射为大写语言代码并提交文本，返回首个译文。请求失败时返回错误。
//
// 请求正文直接拼接字段，含表单特殊字符的文本需要特别核对。
func (b *DeepL翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	eh := translatehttp.NewClient()
	headers := map[string]string{
		"content-type":  "application/x-www-form-urlencoded",
		"Authorization": "DeepL-Auth-Key " + b.AuthKey,
	}

	dataBytes := "text=" + text + "&target_lang=" + strings.ToUpper(to) + "&source_lang=" + strings.ToUpper(from)

	返回文本, err2 := eh.Post("https://api-free.deepl.com/v2/translate", dataBytes, headers)
	if err2 != nil {
		return "", err2
	}

	翻译结果 := jsondoc.Json解析文本(返回文本, "translations.0.text")

	return 翻译结果, nil
}
