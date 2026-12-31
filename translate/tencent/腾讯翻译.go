package tencent

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/langmap"
)

// E腾讯翻译 保存腾讯翻译所需的设置及语言映射。
type E腾讯翻译 struct {
	AppID    string
	Key      string
	E语言转转换键值 map[string]string
}

// New腾讯翻译 保存腾讯云访问凭据和语言映射，创建时不发请求。
func New腾讯翻译(appID, key string) *E腾讯翻译 {
	return &E腾讯翻译{
		AppID:    appID,
		Key:      key,
		E语言转转换键值: langmap.Codes("auto"),
	}
}

// E取初始化参数 返回构造实例所需的参数名称，不含实际凭据。
func (b *E腾讯翻译) E取初始化参数() []string {
	return []string{"SecretId", "SecretKey"}
}

// E翻译 调用腾讯云北京地域的文本翻译服务，返回目标文本。任一凭据为空或只有空白字符、请求失败或响应缺少译文时返回错误。
//
// 云端错误可通过 GetCode、GetMessage 和 GetRequestId 方法查询。单次请求限时一分钟，不自动重试。
func (b *E腾讯翻译) E翻译(text, from, to string) (string, error) {
	if strings.TrimSpace(b.AppID) == "" || strings.TrimSpace(b.Key) == "" {
		return "", errors.New("AppID 或者 Key 为空")
	}
	req, err := b.request(text, from, to, time.Now())
	if err != nil {
		return "", err
	}
	// 签名绑定主机和正文，拒绝向其他地址转发原文。
	client := http.Client{Timeout: time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", &serviceError{"ClientError.NetworkError", "Fail to get response because " + err.Error(), ""}
	}
	body, err := responseBody(resp)
	if err != nil {
		return "", err
	}
	return translation(resp, body)
}

// request 先映射语言和编码正文，再按腾讯云 TC3-HMAC-SHA256 协议签署将要发送的字节。
// 旧版腾讯云 SDK v1.0.679 只签署 Content-Type 与 Host 两个请求头，日期使用 UTC。
func (b *E腾讯翻译) request(text, from, to string, now time.Time) (*http.Request, error) {
	const host = "tmt.tencentcloudapi.com"
	from, to = langmap.Pair(from, to, b.E语言转转换键值)
	body, err := json.Marshal(struct {
		SourceText, Source, Target string
		ProjectId                  int
	}{text, from, to, 0})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, "https://"+host+"/", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	date := now.UTC().Format("2006-01-02")
	stamp := strconv.FormatInt(now.Unix(), 10)
	scope := date + "/tmt/tc3_request"
	canonical := fmt.Sprintf("POST\n/\n\ncontent-type:application/json\nhost:%s\n\ncontent-type;host\n%x", host, sha256.Sum256(body))
	toSign := fmt.Sprintf("TC3-HMAC-SHA256\n%s\n%s\n%x", stamp, scope, sha256.Sum256([]byte(canonical)))
	mac := []byte("TC3" + b.Key)
	for _, field := range []string{date, "tmt", "tc3_request", toSign} {
		h := hmac.New(sha256.New, mac)
		h.Write([]byte(field))
		mac = h.Sum(nil)
	}
	req.Header.Set("Host", host)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TC-Action", "TextTranslate")
	req.Header.Set("X-TC-Version", "2018-03-21")
	req.Header.Set("X-TC-Region", "ap-beijing")
	req.Header.Set("X-TC-Language", "zh-CN")
	req.Header.Set("X-TC-Timestamp", stamp)
	req.Header.Set("X-TC-RequestClient", "GoEfun")
	req.Header.Set("Authorization", fmt.Sprintf("TC3-HMAC-SHA256 Credential=%s/%s, SignedHeaders=content-type;host, Signature=%x", b.AppID, scope, mac))
	return req, nil
}

// responseBody 读取并关闭应答，兼容传输层未自动展开的 gzip 和 deflate。
func responseBody(resp *http.Response) (body []byte, err error) {
	defer func() {
		if closeErr := resp.Body.Close(); err == nil {
			err = closeErr
		}
	}()
	var reader io.Reader = resp.Body
	switch encoding := resp.Header.Get("Content-Encoding"); encoding {
	case "":
	case "gzip":
		r, err := gzip.NewReader(reader)
		if err != nil {
			return nil, err
		}
		defer r.Close()
		reader = r
	case "deflate":
		r := flate.NewReader(reader)
		defer r.Close()
		reader = r
	default:
		return nil, fmt.Errorf("Content-Encoding not support: %s", encoding)
	}
	return io.ReadAll(reader)
}

// translation 先检查新版和旧版云端错误，再校验 HTTP 状态，区分空译文和缺失字段。
func translation(resp *http.Response, body []byte) (string, error) {
	// 类型名称也会出现在 encoding/json 返回的历史错误文本中。
	type ErrorResponse struct {
		Response struct {
			Error     struct{ Code, Message string }
			RequestId string
		}
	}
	type DeprecatedAPIErrorResponse struct {
		Code              int
		Message, CodeDesc string
	}
	type TextTranslateResponseParams struct {
		TargetText     *string
		Source, Target string
	}
	type Response struct{ Response *TextTranslateResponseParams }
	parseErr := func(err error) error {
		return &serviceError{"ClientError.ParseJsonError", fmt.Sprintf("Fail to parse json content: %s, because: %s", body, err), ""}
	}
	var msg ErrorResponse
	if err := json.Unmarshal(body, &msg); err != nil {
		return "", parseErr(err)
	}
	if e := msg.Response.Error; e.Code != "" {
		return "", &serviceError{e.Code, e.Message, msg.Response.RequestId}
	}
	var old DeprecatedAPIErrorResponse
	if err := json.Unmarshal(body, &old); err != nil {
		return "", parseErr(err)
	}
	if old.Code != 0 {
		return "", &serviceError{old.CodeDesc, old.Message, ""}
	}
	if resp.StatusCode != http.StatusOK {
		return "", &serviceError{"ClientError.HttpStatusCodeError", fmt.Sprintf("Request fail with http status code: %s, with body: %s", resp.Status, body), ""}
	}
	var data Response
	if err := json.Unmarshal(body, &data); err != nil {
		return "", parseErr(err)
	}
	if data.Response == nil || data.Response.TargetText == nil {
		return "", errors.New("腾讯翻译响应缺少译文")
	}
	return *data.Response.TargetText, nil
}

// serviceError 保留历史错误文本及可按接口读取的服务端字段。
type serviceError struct{ code, message, requestID string }

// Error 返回错误码、说明及可用的请求编号。
func (e *serviceError) Error() string {
	text := "[TencentCloudSDKError] Code=" + e.code + ", Message=" + e.message
	if e.requestID != "" {
		text += ", RequestId=" + e.requestID
	}
	return text
}

// GetCode 返回服务错误码或客户端错误码。
func (e *serviceError) GetCode() string { return e.code }

// GetMessage 返回云端或本地错误说明。
func (e *serviceError) GetMessage() string { return e.message }

// GetRequestId 返回请求编号，缺失时为空串。
func (e *serviceError) GetRequestId() string { return e.requestID }
