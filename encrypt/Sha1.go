package encrypt

import (
	"crypto/sha1"
	"encoding/hex"

	"github.com/duolabmeng6/goefun/v2/internal/legacybytes"
)

// Sha1加密 计算输入的 SHA-1 摘要并以小写十六进制文本返回。输入编码规则见 [Md5加密]。仅用于兼容已有校验值。
func Sha1加密(v interface{}) string {
	sum := sha1.Sum(legacybytes.Encode(v))
	return hex.EncodeToString(sum[:])
}

// Sha1加密从文件 读取指定路径的文件并返回小写十六进制 SHA-1 摘要。无法打开或读取文件时返回错误。
func Sha1加密从文件(path string) (encrypt string, err error) {
	return 文件摘要(path, sha1.New())
}
