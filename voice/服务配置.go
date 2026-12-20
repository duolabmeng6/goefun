package voice

import (
	"net/http"
	"time"
)

// Config 供各语音服务的构造函数读取。密钥只用于向显式选择的合成服务发起请求。
// BaseURL 应来自可信配置。含有密钥和样本的配置请勿写入日志。
type Config struct {
	// APIKey 为空时使用对应服务约定的环境变量。
	APIKey string
	// BaseURL 为空时使用服务的默认地址。自定义地址可指向兼容网关。
	BaseURL string
	// Timeout 为单次请求超时，零值使用 60 秒，负数无效。
	Timeout time.Duration
	// HTTPClient 可提供自定义连接池。引擎保留更短的超时，带密钥的请求不跟随重定向。
	HTTPClient *http.Client
	// Options 指定厂商默认参数。单次合成可覆盖，参数名与服务文档保持一致。
	Options Options
}

// Voice 描述一个预置音色。ID 用作合成参数，其他字段是厂商提供的说明。
type Voice struct {
	ID       string
	Name     string
	Note     string
	Language string
	Gender   string
}
