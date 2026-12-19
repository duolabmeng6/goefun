package translate

import "github.com/duolabmeng6/goefun/v3/httpclient"

// translationClient 只约定翻译模块实际使用的两种文本请求。
type translationClient interface {
	// Get 使用服务构造的 URL 获取响应文本。
	Get(url string, headers ...interface{}) (string, error)
	// Post 提交服务指定的正文和请求头，返回响应文本。
	Post(url string, data interface{}, headers ...interface{}) (string, error)
}

// newTranslationClient 为每次翻译创建独立的 HTTP 客户端。包内测试用固定响应隔离外部服务。
var newTranslationClient = func() translationClient { return httpclient.NewHttp() }
