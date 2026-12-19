package encrypt

import (
	"github.com/gogf/gf/crypto/gdes"
)

// DesECB加密 按旧版 DES-ECB 格式加密，密钥须为 8 字节。padding 为 0 时输入长度须为 8 的倍数，为 1 时使用 PKCS#5 填充。
//
// 无效密钥或不支持的填充方式会返回错误。仅用于已有数据格式的兼容。
func DesECB加密(plainText []byte, key []byte, padding int) ([]byte, error) {
	return gdes.EncryptECB(plainText, key, padding)
}

// DesECB解密 用 8 字节密钥还原旧版 DES-ECB 数据。填充方式须与 [DesECB加密] 一致。密文须按 8 字节对齐，错误的填充可能导致 panic。
func DesECB解密(cipherText []byte, key []byte, padding int) ([]byte, error) {
	return gdes.DecryptECB(cipherText, key, padding)
}
