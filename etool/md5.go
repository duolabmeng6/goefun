package etool

import (
	"crypto/md5"
	_ "crypto/md5"
	"encoding/hex"
)

// E取md5从文本 返回文本原始字节的 MD5 小写十六进制摘要，供兼容旧格式使用。
func E取md5从文本(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}

// E取md5 返回数据的 MD5 小写十六进制摘要。不能用来保存密码或认证消息。
func E取md5(data []byte) string {
	h := md5.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// E取数据摘要 返回数据的 MD5 小写十六进制摘要，与 [E取md5] 一致。
func E取数据摘要(data []byte) string {
	h := md5.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}
