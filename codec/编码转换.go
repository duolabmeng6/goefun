package codec

import (
	"encoding/base64"
	"net/url"
)

// Base64编码 按标准 Base64 编码字节切片，必要时在末尾添加等号填充。
func Base64编码(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64解码 将 Base64 文本还原为字符串。忽略解码错误，结果可能为空或不完整。
func Base64解码(data string) string {
	str, _ := base64.StdEncoding.DecodeString(data)
	return string(str)
}

// URL编码 转义单个 URL 查询参数值。空格编码为加号，原有加号编码为 %2B。
func URL编码(str string) string {
	return url.QueryEscape(str)
}

// URL解码 还原 URL 查询值中的百分号转义和加号，转义格式错误时返回空串。
func URL解码(str string) string {
	s, _ := url.QueryUnescape(str)
	return s
}

// URL解析 将 URL 拆分为由 component 位掩码指定的字段。解析失败时返回 nil。
//
// 传 -1 选择全部字段。可按位或组合 scheme 1、host 2、port 4、user 8、pass 16、path 32、query 64 和 fragment 128。
func URL解析(str string, component int) map[string]string {
	u, err := url.Parse(str)
	if err != nil {
		return nil
	}
	pass, _ := u.User.Password()
	keys := [8]string{"scheme", "host", "port", "user", "pass", "path", "query", "fragment"}
	values := [8]string{u.Scheme, u.Hostname(), u.Port(), u.User.Username(), pass, u.Path, u.RawQuery, u.Fragment}
	fields := make(map[string]string)
	for i, k := range keys {
		if component&(1<<i) != 0 {
			fields[k] = values[i]
		}
	}
	return fields
}
