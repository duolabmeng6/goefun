package deepl

import (
	"errors"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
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

// E翻译 将区域标识映射为大写语言代码，与文本一起按表单格式编码并提交，返回首个译文。密钥为空或只有空白字符、请求失败或译文缺失时返回错误。
func (b *DeepL翻译) E翻译(text, from, to string) (string, error) {
	if strings.TrimSpace(b.AuthKey) == "" {
		return "", errors.New("AuthKey 为空")
	}
	from, to = langmap.Pair(from, to, b.E语言转转换键值)

	eh := translatehttp.NewClient()
	headers := map[string]string{
		"content-type":  "application/x-www-form-urlencoded",
		"Authorization": "DeepL-Auth-Key " + b.AuthKey,
	}

	form := "text=" + url.QueryEscape(text) +
		"&target_lang=" + url.QueryEscape(strings.ToUpper(to)) +
		"&source_lang=" + url.QueryEscape(strings.ToUpper(from))

	返回文本, err2 := eh.Post("https://api-free.deepl.com/v2/translate", []byte(form), headers)
	return translatehttp.Text(eh, 返回文本, err2, "translations", "0", "text")
}
