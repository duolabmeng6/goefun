package youdao

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/tidwall/gjson"

	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v3/translate"
)

// E有道翻译 保存有道翻译所需的设置及语言映射。
type E有道翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New有道翻译 保存有道应用标识和密钥，并初始化服务语言映射。
func New有道翻译(appID, key string) *E有道翻译 {
	return &E有道翻译{
		AppID: appID,
		Key:   key,
		E语言转转换键值: map[string]string{
			"Simplified Chinese":  "zh-CHS",
			"Traditional Chinese": "zh-CHT",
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
			"Thai":                "th",
			"Dutch":               "nl",
			"Indonesian":          "id",
			"Vietnamese":          "vi",
		},
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E有道翻译) E取初始化参数() []string {
	return []string{"appKey", "appSecret"}
}

// Encrypt 将服务要求的签名原文转为小写十六进制 SHA-256 摘要。
func (y *E有道翻译) Encrypt(signStr string) string {
	hashAlgorithm := sha256.New()
	hashAlgorithm.Write([]byte(signStr))
	return hex.EncodeToString(hashAlgorithm.Sum(nil))
}

// Truncate 按字节处理签名文本。长度不超过 20 时保留原文，否则连接开头 10 字节、十进制字节长度和末尾 10 字节。截断多字节字符时结果可能不是有效 UTF-8。
func (y *E有道翻译) Truncate(q string) string {
	size := len(q)
	if size <= 20 {
		return q
	}
	return q[:10] + fmt.Sprintf("%d", size) + q[size-10:size]
}

// E翻译 提交带服务签名的表单，读取 translation 字段。缺少配置或访问失败返回错误。
func (b *E有道翻译) E翻译(text, from, to string) (string, error) {
	if b.AppID == "" || b.Key == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}

	语言列表 := translate.New语言列表()
	from = 语言列表.E从区域标识取接口标识(from, b.E语言转转换键值)
	to = 语言列表.E从区域标识取接口标识(to, b.E语言转转换键值)

	data := url.Values{}
	data.Set("from", from)
	data.Set("to", to)
	data.Set("signType", "v3")
	curtime := fmt.Sprintf("%d", time.Now().Unix())
	data.Set("curtime", curtime)
	salt := uuid.New().String()
	signStr := b.AppID + b.Truncate(text) + salt + curtime + b.Key
	sign := b.Encrypt(signStr)
	data.Set("appKey", b.AppID)
	data.Set("q", text)
	data.Set("salt", salt)
	data.Set("sign", sign)

	eh := translatehttp.NewClient()
	返回文本, err2 := eh.Post("https://openapi.youdao.com/api", []byte(data.Encode()), map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})
	if err2 != nil {
		return "", errors.New("访问失败")
	}
	翻译结果 := gjson.Get(返回文本, "translation").String()

	return 翻译结果, nil
}
