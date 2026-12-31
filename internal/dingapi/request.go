// Package dingapi 处理钉钉接口共用的超时、重定向、错误与应答大小限制。
package dingapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Response 是令牌、媒体上传和群消息的应答字段。业务错误时 Message 也可能包含敏感信息。
type Response struct {
	Code    json.Number `json:"errcode"`
	Message string      `json:"errmsg"`
	Token   string      `json:"access_token"`
	Seconds json.Number `json:"expires_in"`
	Media   string      `json:"media_id"`
}

// Do 向指定端点发送一次请求，不跟随重定向。读取至多 1 MiB 的完整应答并检查状态及业务码。
// 群通知不取返回对象，传 nil 时必须收到明确的业务码。错误不回显地址和响应内容。
func Do(req *http.Request, timeout time.Duration, out *Response) error {
	c := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		var cause *url.Error
		if errors.As(err, &cause) {
			return cause.Err
		}
		return err
	}
	defer resp.Body.Close()
	const maxResponse = 1 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return err
	}
	if len(data) > maxResponse {
		return errors.New("钉钉响应超过 1 MiB")
	}
	var result Response
	if json.Unmarshal(data, &result) != nil {
		return errors.New("钉钉响应 JSON 无效")
	}
	if out != nil {
		*out = result
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("钉钉请求收到 HTTP %d", resp.StatusCode)
	}
	if out == nil && result.Code == "" {
		return errors.New("未收到钉钉业务码")
	}
	if result.Code != "" && result.Code != "0" {
		return fmt.Errorf("钉钉业务错误码 %s", result.Code)
	}
	return nil
}
