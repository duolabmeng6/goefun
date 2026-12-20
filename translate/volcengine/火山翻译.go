package volcengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/duolabmeng6/goefun/v3/internal/langmap"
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
//
// 每次请求限时 5 秒，不自动重试或跟随重定向。可在程序启动前用 VOLC_HTTPS_PROXY 和 VOLC_NO_PROXY 设置代理。
// HTTP 状态错误包含服务响应正文，记录日志前请检查是否含敏感内容。
func (b *E火山翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	return b.translateText(translationClient, text, from, to)
}

// translateText 发送单条翻译请求，区分缺失的译文字段与空译文。
func (b *E火山翻译) translateText(client *http.Client, text, from, to string) (string, error) {
	from, to = langmap.Pair(from, to, b.E语言转转换键值)
	body, err := json.Marshal(struct {
		SourceLanguage string
		TargetLanguage string
		TextList       []string
	}{from, to, []string{text}})
	if err != nil {
		return "", err
	}
	req, err := b.signedRequest(body, time.Now())
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("api TranslateText http code %d body %s", resp.StatusCode, raw)
	}
	var result struct {
		ResponseMetadata struct {
			RequestId, Service, Region, Action, Version string
			Error                                       *struct {
				CodeN         int
				Code, Message string
			}
		}
		TranslationList []struct{ Translation *string }
	}
	if err := json.Unmarshal(raw, &result); err != nil {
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
