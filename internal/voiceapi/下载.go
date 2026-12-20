package voiceapi

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v3/voice"
)

// Download 下载可信语音服务返回的临时 HTTPS 地址，不发送认证头、Cookie 或跟随重定向。
// 显式配置 HTTP 网关时允许同主机的 HTTP 地址。不同主机的本地地址和私有 IP 字面量不能用作下载目标。
func (c *Client) Download(ctx context.Context, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("%w，音频地址无效", voice.ErrProvider)
	}
	base, _ := url.Parse(c.BaseURL)
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	same := base != nil && strings.EqualFold(strings.TrimSuffix(base.Hostname(), "."), host)
	if u.Scheme != "https" && !(same && base.Scheme == "http" && u.Scheme == "http") {
		return nil, fmt.Errorf("%w，请使用 HTTPS 音频地址", voice.ErrProvider)
	}
	if !same {
		ip := net.ParseIP(host)
		if ip != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate()) || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.Contains(host, "%") {
			return nil, fmt.Errorf("%w，拒绝本地音频地址", voice.ErrProvider)
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, fmt.Errorf("%w，下载请求格式错误", voice.ErrProvider)
	}
	client := c.HTTP
	client.Jar = nil
	resp, err := send(&client, req)
	if err != nil {
		return nil, err
	}
	return Audio(resp)
}
