package bing

import (
	"errors"
	"strings"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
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
	返回文本, _ := eh.Get("https://edge.microsoft.com/translate/auth")
	authorization := 返回文本
	if authorization == "" {
		return "", errors.New("获取token失败")
	}
	authorization = "Bearer " + authorization
	url := "https://api.cognitive.microsofttranslator.com/translate?from={源语言}&to={目标语言}&api-version=3.0&includeSentenceLength=true"
	url = strings.Replace(url, "{源语言}", from, -1)
	url = strings.Replace(url, "{目标语言}", to, -1)
	header := `
:authority: api.cognitive.microsofttranslator.com
:method: POST
:path: /translate?from=&to=zh-CHS&api-version=3.0&includeSentenceLength=true
:scheme: https
accept: */*
accept-language: zh-CN,zh;q=0.9,en;q=0.8,en-GB;q=0.7,en-US;q=0.6
authorization: 参_authorization
content-length: 140
content-type: application/json
origin: https://gsp.lazada-seller.cn
referer: https://gsp.lazada-seller.cn/
sec-ch-ua: "Not?A_Brand";v="8", "Chromium";v="108", "Microsoft Edge";v="108"
sec-ch-ua-mobile: ?0
sec-ch-ua-platform: "Windows"
sec-fetch-dest: empty
sec-fetch-mode: cors
sec-fetch-site: cross-site
user-agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 Edg/108.0.1462.46"""
`
	header = strings.Replace(header, "参_authorization", authorization, -1)

	返回文本, err2 := eh.Post(url, `[{"Text":"`+text+`"}]`, header)
	if err2 != nil {
		return "", err2
	}

	翻译结果 := jsondoc.Json解析文本(返回文本, "0.translations.0.text")

	return 翻译结果, nil
}
