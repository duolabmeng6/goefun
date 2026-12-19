package bing

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/tidwall/gjson"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/translate"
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

// E翻译 先请求临时令牌，再提交翻译请求并读取首个译文。缺少令牌或请求失败时返回错误。
func (b *E必应免费翻译) E翻译(text, from, to string) (string, error) {

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	eh := translatehttp.NewClient()
	token, err := eh.Get("https://edge.microsoft.com/translate/auth")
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
	if err != nil {
		return "", err
	}

	翻译结果 := gjson.Get(返回文本, "0.translations.0.text").String()

	return 翻译结果, nil
}
