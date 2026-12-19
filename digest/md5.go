package digest

import (
	"crypto/md5"

	"encoding/hex"
)

// E取md5从文本 返回文本原始字节的 MD5 小写十六进制摘要，供兼容旧格式使用。
func E取md5从文本(str string) string {
	return E取md5([]byte(str))
}

// E取md5 返回数据的 MD5 小写十六进制摘要。不能用来保存密码或认证消息。
func E取md5(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

// E取数据摘要 返回数据的 MD5 小写十六进制摘要，与 [E取md5] 一致。
func E取数据摘要(data []byte) string {
	return E取md5(data)
}
