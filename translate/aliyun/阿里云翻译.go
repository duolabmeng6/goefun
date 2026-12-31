package aliyun

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
	"github.com/duolabmeng6/goefun/v2/internal/uuid"
)

// E阿里云翻译 保存阿里云翻译所需的设置及语言映射。
type E阿里云翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New阿里云翻译 保存阿里云访问配置和服务语言映射，构造时不连接服务。
func New阿里云翻译(appID, key string) *E阿里云翻译 {
	return &E阿里云翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E阿里云翻译) E取初始化参数() []string {
	return []string{"Access Key ID", "Access Key Secret"}
}

// E翻译 向阿里云提交纯文本并返回通用场景的译文。任一凭据为空或只有空白字符、请求失败或响应缺少译文时返回空字符串和错误。
//
// 请求不会跟随重定向。服务端返回的空译文视为成功，缺失译文字段时返回错误。
func (b *E阿里云翻译) E翻译(text, from, to string) (string, error) {
	if strings.TrimSpace(b.AppID) == "" || strings.TrimSpace(b.Key) == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	nonce := strings.ReplaceAll(uuid.New(), "-", "")
	req, err := b.request(text, from, to, time.Now().UTC().Format(time.RFC3339), nonce)
	if err != nil {
		return "", err
	}
	return b.translateGeneral(req, text)
}

// request 按 TranslateGeneral 2018-10-12 的 RPC 1.0 格式签名。业务字段只写入表单，签名同时覆盖查询串与表单。
func (b *E阿里云翻译) request(text, from, to, date, nonce string) (*http.Request, error) {
	const action, version = "TranslateGeneral", "2018-10-12"
	from, to = langmap.Pair(from, to, b.E语言转转换键值)
	params := url.Values{
		"FormatType": {"text"},
		"Scene":      {"general"},
		// 旧客户端经 JSON 中转，每个非法 UTF-8 字节转换为一个替代字符。
		"SourceLanguage": {string([]rune(from))},
		"TargetLanguage": {string([]rune(to))},
		"SourceText":     {string([]rune(text))},
	}
	body := params.Encode()
	query := url.Values{
		"Action":           {action},
		"Version":          {version},
		"Format":           {"json"},
		"SignatureMethod":  {"HMAC-SHA1"},
		"SignatureVersion": {"1.0"},
		"AccessKeyId":      {b.AppID},
		"Timestamp":        {date},
		"SignatureNonce":   {nonce},
	}
	for key, values := range query {
		params[key] = values
	}
	// Go 的 QueryEscape 已逐字节转换 * 并保留 ~。规范串将空格编码为 %20，整个串再转义一次。
	canonical := strings.ReplaceAll(params.Encode(), "+", "%20")
	mac := hmac.New(sha1.New, []byte(b.Key+"&"))
	io.WriteString(mac, "POST&%2F&"+url.QueryEscape(canonical))
	query.Set("Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	req, err := http.NewRequest(http.MethodPost, "https://mt.cn-hangzhou.aliyuncs.com/?"+query.Encode(), strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Acs-Version", version)
	req.Header.Set("X-Acs-Action", action)
	return req, nil
}

// rpcClient 与原客户端一样复用连接，不设置整个请求的超时。签名和原文只发给固定端点。
var rpcClient = &http.Client{
	Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// translateGeneral 发送一次翻译请求。网络错误不带含访问标识和签名的 URL。
func (b *E阿里云翻译) translateGeneral(req *http.Request, text string) (string, error) {
	resp, err := rpcClient.Do(req)
	if err != nil {
		var target *url.Error
		if errors.As(err, &target) {
			err = target.Err
		}
		if safe := b.redact(err.Error(), text, req.URL.Query().Get("Signature")); safe != err.Error() {
			return "", errors.New(safe)
		}
		return "", err
	}
	defer resp.Body.Close()
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	var body map[string]any
	err = dec.Decode(&body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", b.serviceError(resp.StatusCode, body, text, req.URL.Query().Get("Signature"))
	}
	if err != nil {
		return "", err
	}
	data, _ := body["Data"].(map[string]any)
	for _, value := range []any{body["RequestId"], body["Message"], data["WordCount"], data["Translated"]} {
		switch value.(type) {
		case nil, string, json.Number, bool:
		default:
			return "", errors.New("阿里云翻译响应字段格式错误")
		}
	}
	if code := body["Code"]; code != nil {
		n, err := responseCode(code)
		if err != nil {
			return "", err
		}
		if n != 200 {
			return "", fmt.Errorf("阿里云翻译失败，错误码 %d", n)
		}
	}
	if data["Translated"] == nil {
		return "", errors.New("阿里云翻译响应缺少译文")
	}
	return fmt.Sprint(data["Translated"]), nil
}

// responseCode 保留旧客户端读取字符串或数字状态码的规则。只有带小数点时才按浮点数读取，再截去小数部分。
func responseCode(value any) (int32, error) {
	switch value {
	case true:
		return 1, nil
	case false, "":
		return 0, nil
	}
	s := fmt.Sprint(value)
	if !strings.Contains(s, ".") {
		s, _, _ = strings.Cut(strings.ToLower(s), "e")
	}
	var n float64
	if err := json.NewDecoder(strings.NewReader(s)).Decode(&n); err != nil || n > math.MaxInt32 || n < math.MinInt32 {
		return 0, errors.New("阿里云翻译响应状态码无效")
	}
	return int32(n), nil
}

// serviceError 只转述服务错误码、提示和请求编号。隐藏服务可能回显的原文、凭据与签名。
func (b *E阿里云翻译) serviceError(status int, body map[string]any, text, signature string) error {
	field := func(upper, lower string) string {
		value := body[upper]
		if value == nil {
			value = body[lower]
		}
		switch value.(type) {
		case string, json.Number:
			return b.redact(fmt.Sprint(value), text, signature)
		}
		return ""
	}
	return fmt.Errorf("阿里云翻译 HTTP %d，错误码 %s，%s，请求编号 %s", status, field("Code", "code"), field("Message", "message"), field("RequestId", "requestId"))
}

// redact 隐去传输错误和服务提示中的凭据、签名及原文，包括查询串与表单的转义形式。
func (b *E阿里云翻译) redact(s, text, signature string) string {
	for _, secret := range []string{signature, b.Key, b.AppID, string([]rune(text))} {
		if secret != "" {
			encoded := url.QueryEscape(secret)
			s = strings.ReplaceAll(s, encoded, "***")
			s = strings.ReplaceAll(s, strings.ReplaceAll(encoded, "+", "%20"), "***")
			s = strings.ReplaceAll(s, secret, "***")
		}
	}
	return s
}
