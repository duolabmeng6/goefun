package encrypt

import (
	"crypto/des"
	"errors"
)

// DesECB加密 按旧版 DES-ECB 格式加密，密钥须为 8 字节。padding 为 0 时输入长度须为 8 的倍数，为 1 时使用 PKCS#5 填充。
//
// 长度不符或不支持的填充方式会返回错误。仅用于已有数据格式的兼容。
func DesECB加密(plainText []byte, key []byte, padding int) ([]byte, error) {
	if padding != 0 && padding != 1 {
		return nil, errors.New("padding type error")
	}
	if padding == 0 && len(plainText)%des.BlockSize != 0 {
		return nil, errors.New("text length invalid")
	}
	block, err := des.NewCipher(key)
	if err != nil {
		return nil, err
	}
	var out []byte
	if padding == 1 {
		out = 分组填充(plainText, des.BlockSize)
	} else {
		out = make([]byte, len(plainText))
		copy(out, plainText)
	}
	for i := 0; i < len(out); i += des.BlockSize {
		block.Encrypt(out[i:], out[i:])
	}
	return out, nil
}

// DesECB解密 用 8 字节密钥还原旧版 DES-ECB 数据。填充方式须与 [DesECB加密] 一致。
//
// 密文未按 8 字节对齐、填充无效或密钥长度不符时返回错误。
func DesECB解密(cipherText []byte, key []byte, padding int) ([]byte, error) {
	block, err := des.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if padding != 0 && padding != 1 {
		return nil, errors.New("padding type error")
	}
	if len(cipherText)%des.BlockSize != 0 {
		return nil, errors.New("text length invalid")
	}
	out := make([]byte, len(cipherText))
	for i := 0; i < len(out); i += des.BlockSize {
		block.Decrypt(out[i:], cipherText[i:])
	}
	if padding == 1 {
		return 去分组填充(out, des.BlockSize)
	}
	return out, nil
}
