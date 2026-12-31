// Package webhook 通过钉钉群机器人的 Webhook 发送文本和 Markdown 消息。
// 请妥善保存 Webhook 地址和签名密钥，避免在日志中输出。
package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/dingapi"
)

// E钉钉机器人 持有一个群机器人的 Webhook 地址和密钥。
type E钉钉机器人 struct {
	WebHookUrl string
	Secret     string
}

// New钉钉机器人 保存 Webhook 地址和签名密钥，供后续发送使用。创建实例时不发请求。
func New钉钉机器人(WebHookUrl, secret string) *E钉钉机器人 {
	return &E钉钉机器人{WebHookUrl: WebHookUrl, Secret: secret}
}

// textContent 保留空文本，与平台字段对应。
type textContent struct {
	Content string `json:"content"`
}

// markdownContent 传递标题与 Markdown 正文。
type markdownContent struct {
	Text  string `json:"text"`
	Title string `json:"title"`
}

// message 只发送与消息类型对应的一个正文，未指定提醒时省略 at。
type message struct {
	At       *mention         `json:"at,omitempty"`
	Markdown *markdownContent `json:"markdown,omitempty"`
	Kind     string           `json:"msgtype"`
	Text     *textContent     `json:"text,omitempty"`
}

// mention 通过指针区分未设置的字段、空列表和 nil 列表。
type mention struct {
	Phones *[]string `json:"atMobiles,omitempty"`
	IDs    *[]string `json:"atUserIds,omitempty"`
	All    bool      `json:"isAtAll"`
}

// E发送文本消息 发送文本并检查服务端返回的 errcode。仅 HTTP 200 且 errcode 为零时成功，请求限时 15 秒且不跟随跳转。
//
// atIdType 为 1 时 at 填手机号，为 2 时填用户 ID，为 3 时提醒所有人。其他值不指定提醒对象。
func (t *E钉钉机器人) E发送文本消息(text string, atIdType int, at ...string) error {
	return t.send(message{Kind: "text", Text: &textContent{Content: text}}, atIdType, at)
}

// E发送markdown消息 发送带标题的 Markdown 文本。提醒参数含义见 [E钉钉机器人.E发送文本消息]。
//
// 仅 HTTP 200 且业务码为零时成功。请求限时 15 秒，不跟随跳转。成功说明接口已接受请求，无法确认收件人已经阅读。
func (t *E钉钉机器人) E发送markdown消息(title, text string, atIdType int, at ...string) error {
	return t.send(message{Kind: "markdown", Markdown: &markdownContent{Text: text, Title: title}}, atIdType, at)
}

// send 统一构造提醒字段、发送请求和关闭响应，两种消息使用相同的成功条件。
func (t *E钉钉机器人) send(msg message, mode int, targets []string) error {
	switch mode {
	case 1:
		msg.At = &mention{Phones: &targets}
	case 2:
		msg.At = &mention{IDs: &targets}
	case 3:
		msg.At = &mention{All: true}
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, t.WebHookUrl, bytes.NewReader(b))
	if err != nil {
		return errors.New("钉钉 Webhook 地址无效")
	}
	// 只解析一次地址。在同一个请求上更新查询参数，保留原有参数及路径。
	u := req.URL
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return errors.New("钉钉 Webhook 地址无效")
	}
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(t.Secret))
	mac.Write([]byte(timestamp + "\n" + t.Secret))
	query.Set("timestamp", timestamp)
	query.Set("sign", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	u.RawQuery = query.Encode()
	req.Header.Set("Content-Type", "application/json")
	return dingapi.Do(req, 15*time.Second, nil)
}
