package volcengine

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/volcengine/volc-sdk-golang/base"

	"github.com/duolabmeng6/goefun/v3/jsondoc"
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

// E翻译 调用火山机器翻译服务并取第一项译文。凭据不完整或 SDK 请求失败时返回错误。
func (b *E火山翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	kAccessKey := b.AppID
	kSecretKey := b.Key
	kServiceVersion := "2020-06-01"

	var (
		ServiceInfo = &base.ServiceInfo{
			Timeout: 5 * time.Second,
			Host:    "open.volcengineapi.com",
			Header: http.Header{
				"Accept": []string{"application/json"},
			},
			Credentials: base.Credentials{Region: base.RegionCnNorth1, Service: "translate"},
		}
		ApiInfoList = map[string]*base.ApiInfo{
			"TranslateText": {
				Method: http.MethodPost,
				Path:   "/",
				Query: url.Values{
					"Action":  []string{"TranslateText"},
					"Version": []string{kServiceVersion},
				},
			},
		}
	)

	client := base.NewClient(ServiceInfo, ApiInfoList)
	client.SetAccessKey(kAccessKey)
	client.SetSecretKey(kSecretKey)

	//resp, code, err := client.Json("TranslateText", nil, `{"SourceLanguage":"`+from+`,"TargetLanguage":"`+to+`","TextList":["`+text+`"]}`)
	resp, _, err := client.Json("TranslateText", nil, `{"SourceLanguage":"`+from+`","TargetLanguage":"`+to+`","TextList":["`+text+`"]}`)
	if err != nil {
		return "", err
	}

	翻译结果 := jsondoc.Json解析文本(string(resp), "TranslationList.0.Translation")

	return 翻译结果, nil
}
