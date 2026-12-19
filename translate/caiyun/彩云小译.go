package caiyun

import (
	"errors"

	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E彩云小译 保存彩云小译所需的设置及语言映射。
type E彩云小译 struct {
	Token    string
	E语言转转换键值 map[string]string
}

// New彩云小译 保存彩云令牌和支持的语言映射，创建时不发请求。
func New彩云小译(token string) *E彩云小译 {
	return &E彩云小译{
		Token: token,
		E语言转转换键值: map[string]string{
			"auto":                "auto",
			"Simplified Chinese":  "zh",
			"Traditional Chinese": "zh",
			"English":             "en",
			"Japanese":            "jp",
		},
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E彩云小译) E取初始化参数() []string {
	return []string{"Token"}
}

// E翻译 提交文本及转换后的语言对，从响应的 target 字段取译文。令牌为空或请求失败时返回错误。
func (b *E彩云小译) E翻译(text, from, to string) (string, error) {
	if b.Token == "" {
		return "", errors.New("Token 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	baseURL := "http://api.interpreter.caiyunai.com/v1/translator"
	postData := map[string]interface{}{
		"source":     text,
		"trans_type": from + "2" + to,
		"request_id": "demo",
		"detect":     true,
	}
	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Post(baseURL, postData, map[string]string{
		"Content-Type":    "application/json",
		"x-authorization": "token " + b.Token,
	})

	if err2 != nil {
		return "", errors.New("访问失败")
	}
	翻译结果 := jsondoc.Json解析文本(返回文本, "target")

	return 翻译结果, nil
}
