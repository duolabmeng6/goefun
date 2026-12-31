// Package translatetest 为翻译适配器测试提供本地响应和请求记录。
package translatetest

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
)

// Sample 在内存中提供指定响应，并只保留验证所需的调用信息。
type Sample struct {
	Reply   string
	Token   bool
	Fail    bool
	Actions []string
	Request string
}

// E取状态码 为内存中的成功请求返回 200。模拟网络错误时不读取状态码。
func (s *Sample) E取状态码() int { return 200 }

// Get 记录查询地址。需要两次请求的服务先取得本地占位令牌。
func (s *Sample) Get(address string, headers ...interface{}) (string, error) {
	for _, h := range headers {
		if m, ok := h.(map[string]string); ok {
			for key := range m {
				if strings.EqualFold(key, "Cookie") {
					return "", errors.New("翻译请求不应携带预设会话")
				}
			}
		}
	}
	s.Actions = append(s.Actions, "GET")
	s.Request = address
	if s.Fail {
		return "", errors.New("本地模拟失败")
	}
	if s.Token {
		return "local", nil
	}
	return s.Reply, nil
}

// Post 记录固定样本中的请求正文，模拟服务正常应答或网络错误。
func (s *Sample) Post(_ string, value interface{}, _ ...interface{}) (string, error) {
	s.Actions = append(s.Actions, "POST")
	switch v := value.(type) {
	case string:
		s.Request = v
	case []byte:
		s.Request = string(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		s.Request = string(b)
	}
	if s.Fail {
		return "", errors.New("本地模拟失败")
	}
	return s.Reply, nil
}

// Use 在当前串行示例或测试中隔离网页调用，返回恢复函数。
func Use(s *Sample) func() {
	old := translatehttp.NewClient
	translatehttp.NewClient = func() translatehttp.Client { return s }
	return func() { translatehttp.NewClient = old }
}
