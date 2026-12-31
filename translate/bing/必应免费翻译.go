package bing

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
)

// E必应免费翻译 保存必应免费翻译所需的设置及语言映射。
type E必应免费翻译 struct {
	E语言转转换键值 map[string]string
}

// New必应免费翻译 创建无需配置凭据的必应网页翻译实例，实际调用时才获取临时令牌。
func New必应免费翻译() *E必应免费翻译 {
	return &E必应免费翻译{
		E语言转转换键值: langmap.Codes(""),
	}
}

// E取初始化参数 返回空切片，表示此模块不需要初始化参数。
func (b *E必应免费翻译) E取初始化参数() []string {
	return make([]string, 0)
}

// E翻译 先请求临时令牌，再提交翻译请求并读取首个译文。令牌请求失败、提交失败或响应缺少译文时返回错误。
func (b *E必应免费翻译) E翻译(text, from, to string) (string, error) {
	from, to = langmap.Pair(from, to, b.E语言转转换键值)

	eh := translatehttp.NewClient()
	token, err := eh.Get("https://edge.microsoft.com/translate/auth")
	token, err = translatehttp.Text(eh, token, err)
	if err != nil {
		return "", err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("获取token失败")
	}

	query := url.Values{
		"from":                  {from},
		"to":                    {to},
		"api-version":           {"3.0"},
		"includeSentenceLength": {"true"},
	}
	headers := map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json",
	}
	body, err := json.Marshal([]struct{ Text string }{{Text: text}})
	if err != nil {
		return "", err
	}
	返回文本, err := eh.Post("https://api.cognitive.microsofttranslator.com/translate?"+query.Encode(), body, headers)
	return translatehttp.Text(eh, 返回文本, err, "0", "translations", "0", "text")
}
