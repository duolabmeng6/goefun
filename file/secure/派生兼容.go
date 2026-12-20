//go:build !go1.24

package secure

import (
	"crypto/sha256"

	"golang.org/x/crypto/pbkdf2"
)

// deriveKey 在早于 Go 1.24 的工具链上使用原有的 PBKDF2 实现。
func deriveKey(password string, salt [16]byte) [32]byte {
	return [32]byte(pbkdf2.Key([]byte(password), salt[:], iterations, 32, sha256.New))
}
