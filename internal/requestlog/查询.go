// Package requestlog 为 Gin 日志入口提供一致的查询参数脱敏规则。
package requestlog

import (
	"net/url"
	"strings"
)

// Query 保留普通查询串，按键名隐藏常见凭据值，解析失败时隐藏整段。
// 无法识别业务自定义的敏感字段，请勿在地址里放置敏感信息。
func Query(raw string) string {
	if raw == "" {
		return ""
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return "REDACTED"
	}
	changed := false
	for name := range values {
		key := strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' {
				return r + ('a' - 'A')
			}
			if r >= 'a' && r <= 'z' {
				return r
			}
			return -1
		}, name)
		for _, field := range []string{"token", "secret", "password", "passwd", "pwd", "key", "auth", "session", "cookie", "signature", "credential", "ticket", "sign", "code"} {
			if strings.Contains(key, field) {
				values.Set(name, "REDACTED")
				changed = true
				break
			}
		}
	}
	if !changed {
		return raw
	}
	return values.Encode()
}
