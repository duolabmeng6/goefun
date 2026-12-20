package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// aes参数 校验密钥和第一个初始化向量。省略向量时沿用旧格式中的固定值。
func aes参数(key []byte, iv [][]byte) (cipher.Block, []byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	if len(iv) == 0 {
		return block, []byte("I Love Go Frame!"), nil
	}
	if len(iv[0]) != aes.BlockSize {
		return nil, nil, errors.New("iv length invalid")
	}
	return block, iv[0], nil
}

// Aes加密 按 AES-CBC 格式加密并填充正文，返回密文。密钥须为 16、24 或 32 字节，长度不符返回错误。
//
// 仅使用第一个初始化向量，长度须为 16 字节，否则返回错误。为兼容旧格式，省略时使用固定默认值。应显式提供每次独立生成的随机向量。
func Aes加密(plainText []byte, key []byte, iv ...[]byte) ([]byte, error) {
	block, vector, err := aes参数(key, iv)
	if err != nil {
		return nil, err
	}
	out := 分组填充(plainText, aes.BlockSize)
	cipher.NewCBCEncrypter(block, vector).CryptBlocks(out, out)
	return out, nil
}

// Aes解密 用与 [Aes加密] 相同的密钥和初始化向量读取 AES-CBC 密文，返回去掉填充的正文。
//
// 密钥、向量或密文长度不符，或填充无效时返回错误。此接口不校验消息真伪。
func Aes解密(cipherText []byte, key []byte, iv ...[]byte) ([]byte, error) {
	block, vector, err := aes参数(key, iv)
	if err != nil {
		return nil, err
	}
	if len(cipherText) < aes.BlockSize {
		return nil, errors.New("cipherText too short")
	}
	if len(cipherText)%aes.BlockSize != 0 {
		return nil, errors.New("cipherText is not a multiple of the block size")
	}
	out := make([]byte, len(cipherText))
	cipher.NewCBCDecrypter(block, vector).CryptBlocks(out, cipherText)
	return 去分组填充(out, aes.BlockSize)
}

// AesCFB加密 按 AES-CFB 格式加密，把补零字节数写入 padding。密钥和向量长度见 [Aes加密]。
//
// padding 为 nil 时返回错误。正文已对齐时仍补一整块，解密时须同时提供相同的初始化向量和补零字节数。
func AesCFB加密(plainText []byte, key []byte, padding *int, iv ...[]byte) ([]byte, error) {
	block, vector, err := aes参数(key, iv)
	if err != nil {
		return nil, err
	}
	if padding == nil {
		return nil, errors.New("padding is nil")
	}
	*padding = aes.BlockSize - len(plainText)%aes.BlockSize
	out := make([]byte, len(plainText)+*padding)
	copy(out, plainText)
	cipher.NewCFBEncrypter(block, vector).XORKeyStream(out, out)
	return out, nil
}

// AesCFB解密 还原由 [AesCFB加密] 生成的密文，并从末尾移除 unPadding 个字节。
//
// 请使用加密时记录的补零长度和初始化向量。密钥或向量长度不符、密文不足一块或移除长度超出范围时返回错误。
func AesCFB解密(cipherText []byte, key []byte, unPadding int, iv ...[]byte) ([]byte, error) {
	block, vector, err := aes参数(key, iv)
	if err != nil {
		return nil, err
	}
	if len(cipherText) < aes.BlockSize {
		return nil, errors.New("cipherText too short")
	}
	if unPadding < 0 || unPadding > len(cipherText) {
		return nil, errors.New("invalid padding")
	}
	out := make([]byte, len(cipherText)-unPadding)
	cipher.NewCFBDecrypter(block, vector).XORKeyStream(out, cipherText[:len(out)])
	return out, nil
}
