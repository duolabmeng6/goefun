// Copyright 2019 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package encrypt

import (
	"testing"

	"github.com/gogf/gf/encoding/gbase64"

	"github.com/gogf/gf/crypto/gaes"
	"github.com/gogf/gf/test/gtest"
)

var (
	content          = []byte("pibigstar")
	content_16, _    = gbase64.DecodeString("v1jqsGHId/H8onlVHR8Vaw==")
	content_24, _    = gbase64.DecodeString("0TXOaj5KMoLhNWmJ3lxY1A==")
	content_32, _    = gbase64.DecodeString("qM/Waw1kkWhrwzek24rCSA==")
	content_16_iv, _ = gbase64.DecodeString("DqQUXiHgW/XFb6Qs98+hrA==")
	content_32_iv, _ = gbase64.DecodeString("ZuLgAOii+lrD5KJoQ7yQ8Q==")
	// iv 长度必须等于blockSize，只能为16
	iv         = []byte("Hello My GoFrame")
	key_16     = []byte("1234567891234567")
	key_17     = []byte("12345678912345670")
	key_24     = []byte("123456789123456789123456")
	key_32     = []byte("12345678912345678912345678912345")
	keys       = []byte("12345678912345678912345678912346")
	key_err    = []byte("1234")
	key_32_err = []byte("1234567891234567891234567891234 ")

	// CFB 兼容样本的补零长度。
	padding_size      = 16 - len(content)
	content_16_cfb, _ = gbase64.DecodeString("oSmget3aBDT1nJnBp8u6kA==")
)

// TestEncrypt 对照三种合法密钥长度的 CBC 兼容样本。
func TestEncrypt(t *testing.T) {
	gtest.Case(t, func() {
		data, err := Aes加密(content, key_16)
		gtest.Assert(err, nil)
		gtest.Assert(data, []byte(content_16))
		data, err = Aes加密(content, key_24)
		gtest.Assert(err, nil)
		gtest.Assert(data, []byte(content_24))
		data, err = Aes加密(content, key_32)
		gtest.Assert(err, nil)
		gtest.Assert(data, []byte(content_32))
		data, err = Aes加密(content, key_16, iv)
		gtest.Assert(err, nil)
		gtest.Assert(data, []byte(content_16_iv))
		data, err = Aes加密(content, key_32, iv)
		gtest.Assert(err, nil)
		gtest.Assert(data, []byte(content_32_iv))
	})
}

// TestDecrypt 核对既有 CBC 样本还原的字节内容。
func TestDecrypt(t *testing.T) {
	gtest.Case(t, func() {
		decrypt, err := Aes解密([]byte(content_16), key_16)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)

		decrypt, err = Aes解密([]byte(content_24), key_24)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)

		decrypt, err = Aes解密([]byte(content_32), key_32)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)

		decrypt, err = Aes解密([]byte(content_16_iv), key_16, iv)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)

		decrypt, err = Aes解密([]byte(content_32_iv), key_32, iv)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)

		_, err = Aes解密([]byte(content_32_iv), keys, iv)
		gtest.Assert(err, "invalid padding")
	})
}

// TestEncryptErr 验证加密拒绝非法密钥长度。
func TestEncryptErr(t *testing.T) {
	gtest.Case(t, func() {
		// encrypt key error
		_, err := Aes加密(content, key_err)
		gtest.AssertNE(err, nil)
	})
}

// TestDecryptErr 验证解密处理无效密钥和错误密文长度。
func TestDecryptErr(t *testing.T) {
	gtest.Case(t, func() {
		// decrypt key error
		encrypt, err := Aes加密(content, key_16)
		gtest.Assert(err, nil)
		_, err = Aes解密(encrypt, key_err)
		gtest.AssertNE(err, nil)

		// decrypt content too short error
		_, err = Aes解密([]byte("test"), key_16)
		gtest.AssertNE(err, nil)

		// decrypt content size error
		_, err = Aes解密(key_17, key_16)
		gtest.AssertNE(err, nil)
	})
}

// TestPKCS5UnPaddingErr 保留底层库的填充参数错误回归测试。
func TestPKCS5UnPaddingErr(t *testing.T) {
	gtest.Case(t, func() {
		// PKCS5UnPadding blockSize zero
		_, err := gaes.PKCS5UnPadding(content, 0)
		gtest.AssertNE(err, nil)

		// PKCS5UnPadding src len zero
		_, err = gaes.PKCS5UnPadding([]byte(""), 16)
		gtest.AssertNE(err, nil)

		// PKCS5UnPadding src len > blockSize
		_, err = gaes.PKCS5UnPadding(key_17, 16)
		gtest.AssertNE(err, nil)

		// PKCS5UnPadding src len > blockSize
		_, err = gaes.PKCS5UnPadding(key_32_err, 32)
		gtest.AssertNE(err, nil)
	})
}

// TestEncryptCFB 核对旧格式的补零长度和密文。
func TestEncryptCFB(t *testing.T) {
	gtest.Case(t, func() {
		var padding int = 0
		data, err := AesCFB加密(content, key_16, &padding, iv)
		gtest.Assert(err, nil)
		gtest.Assert(padding, padding_size)
		gtest.Assert(data, []byte(content_16_cfb))
	})
}

// TestDecryptCFB 核对旧格式去掉补零后的内容。
func TestDecryptCFB(t *testing.T) {
	gtest.Case(t, func() {
		decrypt, err := AesCFB解密([]byte(content_16_cfb), key_16, padding_size, iv)
		gtest.Assert(err, nil)
		gtest.Assert(decrypt, content)
	})
}
