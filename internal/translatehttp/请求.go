// Package translatehttp 为网页翻译适配器提供共用的请求接口。
package translatehttp

import "github.com/duolabmeng6/goefun/v2/httpclient"

// Client 提供文本请求和最近一次响应的状态码。
type Client interface {
	// Get 使用服务构造的 URL 获取响应文本。
	Get(url string, headers ...interface{}) (string, error)
	// Post 提交服务指定的正文和请求头，返回响应文本。
	Post(url string, data interface{}, headers ...interface{}) (string, error)
	// E取状态码 返回最近一次收到的 HTTP 状态码。
	E取状态码() int
}

// NewClient 为每次翻译创建独立的 HTTP 客户端。包内测试用固定响应隔离外部服务。
var NewClient = func() Client { return httpclient.NewHttp() }
