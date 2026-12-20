// Package voiceapi 复用语音服务的请求配置、参数覆盖和响应大小限制。
package voiceapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/duolabmeng6/goefun/v2/voice"
)

// Service 定义一个服务的根地址、可省略的合成路径和密钥来源。
type Service struct {
	URL, Path, Env string
	// KeyHeader 为空时使用 Bearer 认证，非空时将密钥放入对应请求头。
	KeyHeader string
}

// Client 保存已经校验的服务配置。构造后不再修改，可供多个角色使用。
type Client struct {
	BaseURL   string
	Key       string
	HTTP      http.Client
	keyHeader string
	defaults  map[string]json.RawMessage
}

// New 创建独立客户端，保留调用方更短的超时和自定义传输层。不会更改外部客户端。
func New(cfg voice.Config, service Service) (*Client, error) {
	key := cfg.APIKey
	if key == "" {
		key = os.Getenv(service.Env)
	}
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, "\r\n") || cfg.Timeout < 0 {
		return nil, fmt.Errorf("%w，请检查密钥和超时", voice.ErrConfig)
	}
	base := cfg.BaseURL
	if base == "" {
		base = service.URL
	}
	base = strings.TrimSuffix(strings.TrimRight(base, "/"), service.Path)
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" && u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("%w，服务地址需要有效的 HTTP 或 HTTPS 根地址", voice.ErrConfig)
	}
	c := &Client{BaseURL: base, Key: key, keyHeader: service.KeyHeader}
	if cfg.HTTPClient != nil {
		c.HTTP = *cfg.HTTPClient
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = time.Minute
	}
	if c.HTTP.Timeout <= 0 || c.HTTP.Timeout > cfg.Timeout {
		c.HTTP.Timeout = cfg.Timeout
	}
	// 特殊 API Key 请求头不会被 net/http 自动移除，禁止带认证的请求跳转。
	c.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	raw, err := json.Marshal(cfg.Options)
	if err != nil || json.Unmarshal(raw, &c.defaults) != nil {
		return nil, fmt.Errorf("%w，无法编码默认参数", voice.ErrConfig)
	}
	return c, nil
}

// Apply 将已复制的默认参数和本次覆盖项按顺序写入新建的参数结构体，忽略空值并拒绝未知字段。
func (c *Client) Apply(dst any, overrides ...voice.Options) error {
	values := make(map[string]json.RawMessage, len(c.defaults))
	for k, v := range c.defaults {
		if string(v) != "null" {
			values[k] = v
		}
	}
	for _, options := range overrides {
		for k, v := range options {
			if v == nil {
				continue
			}
			raw, err := json.Marshal(v)
			if err != nil {
				return fmt.Errorf("%w，无法编码参数 %q", voice.ErrConfig, k)
			}
			if string(raw) != "null" {
				values[k] = raw
			}
		}
	}
	data, err := json.Marshal(values)
	if err != nil {
		return fmt.Errorf("%w，参数编码失败", voice.ErrConfig)
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return fmt.Errorf("%w，%v", voice.ErrConfig, err)
	}
	return nil
}

// Request 向指定服务路径发送请求。空数据发 GET，其他数据发 JSON POST，io.Reader 原样传输。
// 成功时调用者负责关闭响应体。失败信息不回显密钥、响应正文或合成原文。
func (c *Client) Request(ctx context.Context, path string, body any, headers http.Header) (*http.Response, error) {
	method := http.MethodPost
	var reader io.Reader
	switch v := body.(type) {
	case nil:
		method = http.MethodGet
	case io.Reader:
		reader = v
	default:
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("%w，无法编码请求", voice.ErrConfig)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("%w，无效的请求地址", voice.ErrConfig)
	}
	if headers != nil {
		req.Header = headers.Clone()
	}
	if body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.keyHeader == "" {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	} else {
		req.Header.Set(c.keyHeader, c.Key)
	}
	return send(&c.HTTP, req)
}

// send 将请求失败归类，并保留取消和超时语义。
func send(client *http.Client, req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, context.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w，%w", voice.ErrProvider, context.DeadlineExceeded)
		}
		return nil, fmt.Errorf("%w，连接失败", voice.ErrProvider)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("%w，HTTP %d", voice.ErrProvider, resp.StatusCode)
	}
	return resp, nil
}

// Read 读取并关闭非流式响应，拒绝空响应和超过 64 MiB 的内容。
func Read(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	const limit = 64 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w，读取响应失败 %w", voice.ErrProvider, err)
	}
	if len(b) == 0 || len(b) > limit {
		return nil, fmt.Errorf("%w，响应为空或超过 64 MiB", voice.ErrProvider)
	}
	return b, nil
}
