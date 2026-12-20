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

// E发送文本消息 发送文本并检查服务端返回的 errcode。仅 HTTP 200 且 errcode 为零时成功，请求限时 15 秒且不跟随跳转。
//
// atIdType 为 1 时 at 填手机号，为 2 时填用户 ID，为 3 时提醒所有人。其他值不指定提醒对象。
func (t *E钉钉机器人) E发送文本消息(text string, atIdType int, at ...string) error {
	return t.send("text", map[string]string{"content": text}, atIdType, at)
}

// E发送markdown消息 发送带标题的 Markdown 文本。提醒参数含义见 [E钉钉机器人.E发送文本消息]。
//
// 仅返回地址解析、编码、网络或读取错误。请求限时 15 秒，不跟随跳转。当前不核对 HTTP 状态和业务错误码，返回 nil 无法证明消息已送达。
func (t *E钉钉机器人) E发送markdown消息(title, text string, atIdType int, at ...string) error {
	return t.send("markdown", map[string]string{"title": title, "text": text}, atIdType, at)
}

// send 统一构造提醒字段、发送请求和关闭响应，按两种命令各自的约定处理应答。
func (t *E钉钉机器人) send(kind string, content map[string]string, mode int, targets []string) error {
	msg := map[string]any{"msgtype": kind, kind: content}
	switch mode {
	case 1, 2:
		field := "atMobiles"
		if mode == 2 {
			field = "atUserIds"
		}
		msg["at"] = map[string]any{field: targets, "isAtAll": false}
	case 3:
		msg["at"] = map[string]bool{"isAtAll": true}
	}
	address, err := t.getURL()
	if err != nil {
		return err
	}
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, address, bytes.NewReader(b))
	if err != nil {
		return errors.New("钉钉 Webhook 地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	if kind == "markdown" {
		return dingapi.Do(req, 15*time.Second, nil)
	}
	var result dingapi.Response
	if err := dingapi.Do(req, 15*time.Second, &result); err != nil {
		return err
	}
	if result.Code == "" {
		return errors.New("未收到钉钉业务码")
	}
	return nil
}

// getURL 保留已有查询参数，为本次请求重设毫秒时间戳和签名。编码时保留 Base64 中的加号。
func (t *E钉钉机器人) getURL() (string, error) {
	u, err := url.Parse(t.WebHookUrl)
	if err != nil {
		return "", errors.New("钉钉 Webhook 地址无效")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", errors.New("钉钉 Webhook 地址无效")
	}
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(t.Secret))
	mac.Write([]byte(timestamp + "\n" + t.Secret))
	query.Set("timestamp", timestamp)
	query.Set("sign", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	u.RawQuery = query.Encode()
	return u.String(), nil
}
