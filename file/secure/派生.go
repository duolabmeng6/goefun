//go:build go1.24

package secure

import (
	"crypto/pbkdf2"
	"crypto/sha256"
)

// deriveKey 使用标准库派生文件密钥。失败时返回文件层拒绝的全零值。
func deriveKey(password string, salt [16]byte) [32]byte {
	key, err := pbkdf2.Key(sha256.New, password, salt[:], iterations, 32)
	if err != nil {
		return [32]byte{}
	}
	return [32]byte(key)
}
