// Package dingding 通过钉钉群机器人的 Webhook 发送文本和 Markdown 消息。
// 请妥善保存 Webhook 地址和签名密钥，避免在日志中输出。
package dingding

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// E钉钉机器人 持有一个群机器人的 Webhook 地址和密钥。
type E钉钉机器人 struct {
	WebHookUrl string
	Secret     string
}

type response struct {
	Code int    `json:"errcode"`
	Msg  string `json:"errmsg"`
}

// New钉钉机器人 保存带查询参数的 Webhook 地址和签名密钥，供后续发送使用。创建实例时不发请求。
func New钉钉机器人(WebHookUrl, secret string) *E钉钉机器人 {
	return &E钉钉机器人{WebHookUrl: WebHookUrl, Secret: secret}
}

// E发送文本消息 发送文本并检查服务端返回的 errcode。网络、读取、JSON 解析失败或 errcode 非零时返回错误。
//
// atIdType 为 1 时 at 填手机号，为 2 时填用户 ID，为 3 时提醒所有人。其他值不指定提醒对象。
func (t *E钉钉机器人) E发送文本消息(text string, atIdType int, at ...string) error {

	msg := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]string{
			"content": text,
		},
	}
	if atIdType == 1 {
		msg["at"] = map[string]interface{}{
			"atMobiles": at,
			"isAtAll":   false,
		}
	}
	if atIdType == 2 {
		msg["at"] = map[string]interface{}{
			"atUserIds": at,
			"isAtAll":   false,
		}
	}
	if atIdType == 3 {
		msg["at"] = map[string]interface{}{
			"isAtAll": true,
		}
	}

	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	//fmt.Println("发送数据", bytes.NewBuffer(b).String())
	resp, err := http.Post(t.getURL(), "application/json", bytes.NewBuffer(b))
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var r response
	err = json.Unmarshal(body, &r)
	if err != nil {
		return err
	}
	if r.Code != 0 {
		return errors.New(fmt.Sprintf("response error: %s", string(body)))
	}
	return err
}

// E发送markdown消息 发送带标题的 Markdown 文本。提醒参数含义见 [E钉钉机器人.E发送文本消息]。
//
// 仅返回编码、网络或读取错误。当前不核对 HTTP 状态和业务错误码，返回 nil 无法证明消息已送达。
func (t *E钉钉机器人) E发送markdown消息(title, text string, atIdType int, at ...string) error {
	msg := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  text,
		},
	}

	if atIdType == 1 {
		msg["at"] = map[string]interface{}{
			"atMobiles": at,
			"isAtAll":   false,
		}
	}
	if atIdType == 2 {
		msg["at"] = map[string]interface{}{
			"atUserIds": at,
			"isAtAll":   false,
		}
	}
	if atIdType == 3 {
		msg["at"] = map[string]interface{}{
			"isAtAll": true,
		}
	}

	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	resp, err := http.Post(t.getURL(), "application/json", bytes.NewBuffer(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	return err
}

// hmacSha256 使用给定密钥为签名原文计算 HMAC-SHA256，返回标准 Base64 文本。
func (t *E钉钉机器人) hmacSha256(stringToSign string, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// getURL 将毫秒时间戳和签名追加到已带查询参数的 Webhook 地址。
func (t *E钉钉机器人) getURL() string {
	wh := t.WebHookUrl
	timestamp := time.Now().UnixNano() / 1e6
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, t.Secret)
	sign := t.hmacSha256(stringToSign, t.Secret)
	url := fmt.Sprintf("%s&timestamp=%d&sign=%s", wh, timestamp, sign)
	return url
}
