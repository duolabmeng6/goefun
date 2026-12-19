package volcengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/volcengine/volc-sdk-golang/base"

	"github.com/duolabmeng6/goefun/v3/translate"
)

// E火山翻译 保存火山翻译所需的设置及语言映射。
type E火山翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New火山翻译 保存火山引擎访问配置与语言映射，构造时不连接服务。
func New火山翻译(appID, key string) *E火山翻译 {
	return &E火山翻译{
		AppID: appID,
		Key:   key,
		E语言转转换键值: map[string]string{
			"Auto":                "auto",
			"Simplified Chinese":  "zh",
			"Traditional Chinese": "zh-Hant",
			"Classical Chinese":   "lzh",
			"English":             "en",
			"Japanese":            "ja",
			"Korean":              "ko",
			"French":              "fr",
			"Spanish":             "es",
			"Portuguese":          "pt",
			"Italian":             "it",
			"German":              "de",
			"Russian":             "ru",
			"Arabic":              "ar",
			"Swedish":             "sv",
			"Romanian":            "ro",
			"Thai":                "th",
			"Slovak":              "sk",
			"Dutch":               "nl",
			"Hungarian":           "hu",
			"Greek":               "el",
			"Danish":              "da",
			"Finnish":             "fi",
			"Polish":              "pl",
			"Czech":               "cs",
			"Turkish":             "tr",
			"Lithuanian":          "lt",
			"Latvian":             "lv",
			"Ukrainian":           "uk",
			"Bulgarian":           "bg",
			"Indonesian":          "id",
			"Malay":               "ms",
			"Slovenian":           "sl",
			"Estonian":            "et",
			"Vietnamese":          "vi",
			"Persian":             "fa",
			"Hindi":               "hi",
			"Telugu":              "te",
			"Tamil":               "ta",
			"Urdu":                "ur",
			"Filipino":            "tl",
			"Khmer":               "km",
			"Lao":                 "lo",
			"Bengali":             "bn",
			"Burmese":             "my",
			"Norwegian":           "no",
			"Serbian":             "sr",
			"Croatian":            "hr",
			"Mongolian":           "mn",
			"Hebrew":              "iw",
		},
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E火山翻译) E取初始化参数() []string {
	return []string{"AccessKey", "SecretKey"}
}

// E翻译 通过 HTTPS 向火山引擎提交文本并返回第一项译文。缺少凭据、请求失败或响应缺少译文时返回空字符串和错误。
func (b *E火山翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	return translateText(newClient(b.AppID, b.Key), text, from, to)
}

// newClient 配置火山翻译的 HTTPS 接口，用传入的凭据覆盖 SDK 自动读取的配置。
func newClient(id, key string) *base.Client {
	service := &base.ServiceInfo{
		Timeout:     5 * time.Second,
		Scheme:      "https",
		Host:        "open.volcengineapi.com",
		Header:      http.Header{"Accept": {"application/json"}},
		Credentials: base.Credentials{Region: base.RegionCnNorth1, Service: "translate"},
	}
	client := base.NewClient(service, map[string]*base.ApiInfo{
		"TranslateText": {
			Method: http.MethodPost,
			Path:   "/",
			Query:  url.Values{"Action": {"TranslateText"}, "Version": {"2020-06-01"}},
		},
	})
	client.SetAccessKey(id)
	client.SetSecretKey(key)
	return client
}

// translateText 提交单条文本，检查服务错误并区分缺失的译文字段和空译文。
func translateText(client *base.Client, text, from, to string) (string, error) {
	body, err := json.Marshal(struct {
		SourceLanguage string
		TargetLanguage string
		TextList       []string
	}{from, to, []string{text}})
	if err != nil {
		return "", err
	}
	resp, _, err := client.Json("TranslateText", nil, string(body))
	if err != nil {
		return "", err
	}
	var result struct {
		ResponseMetadata base.ResponseMetadata
		TranslationList  []struct{ Translation *string }
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	if failure := result.ResponseMetadata.Error; failure != nil {
		return "", fmt.Errorf("火山翻译失败，错误码 %s", failure.Code)
	}
	if len(result.TranslationList) == 0 || result.TranslationList[0].Translation == nil {
		return "", errors.New("火山翻译响应缺少译文")
	}
	return *result.TranslationList[0].Translation, nil
}
