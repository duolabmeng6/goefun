package baidu

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"

	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/jsondoc"
	"github.com/duolabmeng6/goefun/v3/random"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E百度翻译 保存百度翻译所需的设置及语言映射。
type E百度翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New百度翻译 保存应用标识、密钥和百度语言标识映射，创建时不发请求。
func New百度翻译(appID, key string) *E百度翻译 {
	return &E百度翻译{
		AppID: appID,
		Key:   key,
		E语言转转换键值: map[string]string{
			"Auto":                "auto",
			"Simplified Chinese":  "zh",
			"Classical Chinese":   "wyw",
			"Traditional Chinese": "cht",
			"English":             "en",
			"Japanese":            "jp",
			"Korean":              "kor",
			"French":              "fra",
			"Spanish":             "spa",
			"Portuguese":          "pt",
			"Italian":             "it",
			"German":              "de",
			"Russian":             "ru",
			"Arabic":              "ara",
			"Swedish":             "swe",
			"Romanian":            "rom",
			"Thai":                "th",
			"Slovak":              "slo",
			"Dutch":               "nl",
			"Hungarian":           "hu",
			"Greek":               "el",
			"Danish":              "dan",
			"Finnish":             "fin",
			"Polish":              "pl",
			"Czech":               "cs",
			"Turkish":             "tr",
			"Lithuanian":          "lit",
			"Latvian":             "lav",
			"Ukrainian":           "ukr",
			"Bulgarian":           "bul",
			"Indonesian":          "id",
			"Malay":               "msa",
			"Slovenian":           "slv",
			"Estonian":            "est",
			"Vietnamese":          "vie",
			"Persian":             "per",
			"Hindi":               "hin",
			"Telugu":              "tel",
			"Tamil":               "tam",
			"Urdu":                "urd",
			"Filipino":            "fil",
			"Khmer":               "khm",
			"Lao":                 "lo",
			"Bengali":             "ben",
			"Burmese":             "bur",
			"Norwegian":           "nor",
			"Serbian":             "srp",
			"Croatian":            "hrv",
			"Mongolian":           "mon",
			"Hebrew":              "heb",
		},
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E百度翻译) E取初始化参数() []string {
	return []string{"appid", "secret"}
}

// E翻译 将区域标识转成百度接口编码，发起翻译并返回首个结果。缺少凭据或访问失败时返回错误。
func (b *E百度翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	// 设置 API 请求参数
	q := text
	fromLang := from
	toLang := to
	salt := random.E取随机数(32768, 65536)
	sign := b.AppID + q + strconv.Itoa(salt) + b.Key
	hash := md5.Sum([]byte(sign))
	sign = hex.EncodeToString(hash[:])

	baseURL := "http://api.fanyi.baidu.com/api/trans/vip/translate"
	url, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	params := url.Query()
	params.Set("appid", b.AppID)
	params.Set("q", q)
	params.Set("from", fromLang)
	params.Set("to", toLang)
	params.Set("salt", strconv.Itoa(salt))
	params.Set("sign", sign)
	url.RawQuery = params.Encode()

	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Get(url.String())
	if err2 != nil {
		return "", errors.New("访问失败")
	}
	翻译结果 := jsondoc.Json解析文本(返回文本, "trans_result.0.dst")

	return 翻译结果, nil
}
