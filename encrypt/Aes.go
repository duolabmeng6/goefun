package encrypt

import "github.com/gogf/gf/crypto/gaes"

// Aes加密 按 AES-CBC 格式加密并填充正文，返回密文。密钥须为 16、24 或 32 字节，长度不符返回错误。
//
// 仅使用第一个初始化向量，长度须为 16 字节，否则可能 panic。为兼容旧格式，省略时使用固定默认值。应显式提供每次独立生成的随机向量。
func Aes加密(plainText []byte, key []byte, iv ...[]byte) ([]byte, error) {
	return gaes.EncryptCBC(plainText, key, iv...)
}

// Aes解密 用与 [Aes加密] 相同的密钥和初始化向量读取 AES-CBC 密文，返回去掉填充的正文。
//
// 密钥或密文长度不符时返回错误，向量长度错误可能 panic。此接口不校验消息真伪。
func Aes解密(cipherText []byte, key []byte, iv ...[]byte) ([]byte, error) {
	return gaes.DecryptCBC(cipherText, key, iv...)
}

// AesCFB加密 按 AES-CFB 格式加密，把补零字节数写入非 nil 的 padding。密钥和向量长度见 [Aes加密]。
//
// 解密时须同时提供相同的初始化向量和补零字节数。
func AesCFB加密(plainText []byte, key []byte, padding *int, iv ...[]byte) ([]byte, error) {
	return gaes.EncryptCFB(plainText, key, padding, iv...)
}

// AesCFB解密 还原由 [AesCFB加密] 生成的密文，并从末尾移除 unPadding 个字节。
//
// 请使用加密时记录的补零长度和初始化向量。密钥不合法或密文不足一块会返回错误，移除长度超出范围可能 panic。
func AesCFB解密(cipherText []byte, key []byte, unPadding int, iv ...[]byte) ([]byte, error) {
	return gaes.DecryptCFB(cipherText, key, unPadding, iv...)

}
