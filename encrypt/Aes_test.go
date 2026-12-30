// Copyright 2019 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package encrypt

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestAes加密 核对三种密钥长度、默认向量和自定义向量下的旧版 CBC 密文，并直接解密既有样本。
func TestAes加密(t *testing.T) {
	const key = "12345678912345678912345678912345"
	iv := [][]byte{[]byte("Hello My GoFrame"), []byte("忽略")}
	for _, tc := range []struct {
		size int
		iv   [][]byte
		want string
	}{
		{16, nil, "v1jqsGHId/H8onlVHR8Vaw=="},
		{24, nil, "0TXOaj5KMoLhNWmJ3lxY1A=="},
		{32, nil, "qM/Waw1kkWhrwzek24rCSA=="},
		{16, iv, "DqQUXiHgW/XFb6Qs98+hrA=="},
		{32, iv, "ZuLgAOii+lrD5KJoQ7yQ8Q=="},
	} {
		k := []byte(key[:tc.size])
		want, err := base64.StdEncoding.DecodeString(tc.want)
		testcheck.NoError(t, err)
		data, err := Aes加密([]byte("pibigstar"), k, tc.iv...)
		if err != nil || !bytes.Equal(data, want) {
			t.Errorf("CBC 密文 %x，期望 %x，错误 %v", data, want, err)
		}
		plain, err := Aes解密(want, k, tc.iv...)
		if err != nil || string(plain) != "pibigstar" {
			t.Errorf("CBC 样本 %q 解密为 %q，错误 %v", tc.want, plain, err)
		}
	}
}

// TestAesCFB加密 核对指定向量的旧版 CFB 样本和默认向量下空正文的整块补零。
func TestAesCFB加密(t *testing.T) {
	key := []byte("1234567891234567")
	iv := []byte("Hello My GoFrame")
	want, err := base64.StdEncoding.DecodeString("oSmget3aBDT1nJnBp8u6kA==")
	testcheck.NoError(t, err)
	var padding int
	data, err := AesCFB加密([]byte("pibigstar"), key, &padding, iv)
	if err != nil || padding != 7 || !bytes.Equal(data, want) {
		t.Errorf("CFB 密文 %x，期望 %x，补零 %d，错误 %v", data, want, padding, err)
	}
	plain, err := AesCFB解密(want, key, 7, iv)
	testcheck.Checkf(t, err == nil && string(plain) == "pibigstar", "CFB 样本解密为 %q，错误 %v", plain, err)
	data, err = AesCFB加密(nil, bytes.Repeat([]byte{16}, 16), &padding)
	if err != nil || padding != 16 || hex.EncodeToString(data) != "f5aa9e420b8af02323be8ac4e85f67d8" {
		t.Errorf("空正文 CFB 密文 %x，补零 %d，错误 %v", data, padding, err)
	}
}

// TestAes分组边界 验证正文末尾的零可往返，填充既不覆盖输入切片也不改写它的预留容量。
func TestAes分组边界(t *testing.T) {
	key := make([]byte, 24)
	for n := 0; n <= 65; n++ {
		buf := bytes.Repeat([]byte{1, 0}, 48)
		want := bytes.Clone(buf)
		cbc, err := Aes加密(buf[:n], key)
		if err != nil || len(cbc) != (n/16+1)*16 {
			t.Fatalf("长度 %d 的 CBC 密文长 %d，错误 %v", n, len(cbc), err)
		}
		plain, err := Aes解密(cbc, key)
		if err != nil || !bytes.Equal(plain, want[:n]) {
			t.Errorf("长度 %d 的 CBC 还原为 %x，错误 %v", n, plain, err)
		}
		var pad int
		cfb, err := AesCFB加密(buf[:n], key, &pad)
		if err != nil || pad != 16-n%16 || len(cfb) != n+pad {
			t.Fatalf("长度 %d 的 CFB 密文长 %d，补零 %d，错误 %v", n, len(cfb), pad, err)
		}
		plain, err = AesCFB解密(cfb, key, pad)
		if err != nil || !bytes.Equal(plain, want[:n]) {
			t.Errorf("长度 %d 的 CFB 还原为 %x，错误 %v", n, plain, err)
		}
		if !bytes.Equal(buf, want) {
			t.Fatalf("长度 %d 的正文所在缓冲区被覆盖", n)
		}
	}
}

// TestAesCFB解密 保留读取至少一块且尾部未对齐的 CFB 密文的能力。
func TestAesCFB解密(t *testing.T) {
	key := make([]byte, 16)
	var pad int
	text := []byte("12345678901234567")
	data, err := AesCFB加密(text, key, &pad)
	testcheck.NoError(t, err)
	plain, err := AesCFB解密(data[:len(text)], key, 0)
	testcheck.Checkf(t, err == nil && bytes.Equal(plain, text), "未对齐密文还原为 %q，错误 %v", plain, err)
}

// TestAes解密 检查错误密钥、密文长度、向量及填充参数均返回错误和 nil 数据。
func TestAes解密(t *testing.T) {
	key := make([]byte, 16)
	var pad int
	check := func(out []byte, err error) {
		t.Helper()
		if out != nil || err == nil {
			t.Errorf("期望 nil 和错误，得到 %x 和 %v", out, err)
		}
	}
	check(Aes加密(nil, key[:15]))
	check(Aes解密(key, key[:15]))
	check(AesCFB加密(nil, key[:15], &pad))
	check(AesCFB解密(key, key[:15], 0))
	check(Aes加密(nil, key, nil))
	check(Aes解密(key, key, key[:15]))
	check(AesCFB加密(nil, key, &pad, key[:15]))
	check(AesCFB解密(key, key, 0, key[:15]))
	check(Aes解密(nil, key))
	check(Aes解密(make([]byte, 17), key))
	check(AesCFB加密(nil, key, nil))
	check(AesCFB解密(key[:15], key, 0))
	check(AesCFB解密(key, key, -1))
	check(AesCFB解密(key, key, 17))
	data, err := base64.StdEncoding.DecodeString("ZuLgAOii+lrD5KJoQ7yQ8Q==")
	testcheck.NoError(t, err)
	check(Aes解密(data, []byte("12345678912345678912345678912346"), []byte("Hello My GoFrame")))
}
