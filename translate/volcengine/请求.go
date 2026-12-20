package volcengine

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// 固定服务地址和已按键名排序的查询参数，发送和签名使用同一份数据。
const (
	host          = "open.volcengineapi.com"
	query         = "Action=TranslateText&Version=2020-06-01"
	contentType   = "application/json"
	signedHeaders = "content-type;host;x-content-sha256;x-date"
)

// translationClient 复用连接池，独立读取火山引擎的代理配置。签名只对当前地址生效。
var translationClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     10 * time.Second,
		Proxy:               http.ProxyURL(translationProxy(os.Getenv("VOLC_HTTPS_PROXY"), os.Getenv("VOLC_NO_PROXY"))),
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// translationProxy 只匹配固定域名的 HTTPS 端口。前置点或星号加点表示仅匹配子域。
func translationProxy(address, exceptions string) *url.URL {
	if address == "" {
		return nil
	}
	for _, item := range strings.Split(exceptions, ",") {
		domain := strings.ToLower(strings.TrimSpace(item))
		if domain == "*" {
			return nil
		}
		domain, port, _ := strings.Cut(domain, ":")
		if port != "" && port != "443" {
			continue
		}
		if strings.HasPrefix(domain, "*.") {
			domain = domain[1:]
		}
		if domain == host || strings.HasSuffix(host, "."+strings.TrimPrefix(domain, ".")) {
			return nil
		}
	}
	proxy, err := url.Parse(address)
	if err != nil || proxy.Scheme == "" || proxy.Host == "" {
		proxy, _ = url.Parse("http://" + address)
	}
	return proxy
}

// signedRequest 按 TranslateText 的请求头顺序和 UTC 日期签名，正文直接使用发送的 JSON 字节。
func (b *E火山翻译) signedRequest(body []byte, now time.Time) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodPost, "https://"+host+"/?"+query, io.NopCloser(bytes.NewReader(body)))
	if err != nil {
		return nil, err
	}
	timestamp := now.UTC().Format("20060102T150405Z")
	date := timestamp[:8]
	sum := fmt.Sprintf("%x", sha256.Sum256(body))
	scope := date + "/cn-north-1/translate/request"
	// 规范请求中，已排序的请求头和签名头名之间有一行空行。
	canonical := strings.Join([]string{
		req.Method, req.URL.Path, req.URL.RawQuery,
		"content-type:" + contentType, "host:" + host, "x-content-sha256:" + sum, "x-date:" + timestamp,
		"", signedHeaders, sum,
	}, "\n")
	target := fmt.Sprintf("HMAC-SHA256\n%s\n%s\n%x", timestamp, scope, sha256.Sum256([]byte(canonical)))
	key := []byte(b.Key)
	for _, part := range append(strings.Split(scope, "/"), target) {
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(part))
		key = mac.Sum(nil)
	}

	req.Header.Set("Accept", contentType)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Host", host)
	// 保留旧服务识别的客户端标识。
	req.Header.Set("User-Agent", "volc-sdk-golang/v1.0.103")
	req.Header.Set("X-Date", timestamp)
	req.Header.Set("X-Content-Sha256", sum)
	req.Header.Set("Authorization", fmt.Sprintf("HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%x", b.AppID, scope, signedHeaders, key))
	return req, nil
}
