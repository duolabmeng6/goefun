package encrypt

import (
	"github.com/gogf/gf/crypto/gsha1"
)

// Sha1加密 计算输入的 SHA-1 摘要并以小写十六进制文本返回。仅用于兼容已有校验值。
func Sha1加密(v interface{}) string {
	return gsha1.Encrypt(v)
}

// Sha1加密从文件 读取指定路径的文件并返回小写十六进制 SHA-1 摘要。无法打开文件时返回错误。
func Sha1加密从文件(path string) (encrypt string, err error) {
	return gsha1.EncryptFile(path)
}
