// Copyright 2018 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package encrypt

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestDesECB加密 核对无填充与 PKCS#5 两种旧格式的密文和还原结果，覆盖空数据和整块输入。
func TestDesECB加密(t *testing.T) {
	key := []byte("11111111")
	for _, tc := range []struct {
		plain string
		pad   int
		want  string
	}{
		{"", 0, ""},
		{"", 1, "ad6a88b4fa37833d"},
		{"\x00", 1, "8f797de62d2e7880"},
		{"12345678", 0, "858b176da8b12503"},
		{"12345678", 1, "858b176da8b12503ad6a88b4fa37833d"},
	} {
		want, err := hex.DecodeString(tc.want)
		testcheck.NoError(t, err)
		data, err := DesECB加密([]byte(tc.plain), key, tc.pad)
		if err != nil || data == nil || !bytes.Equal(data, want) {
			t.Errorf("DES 密文 %x，期望 %x，错误 %v", data, want, err)
		}
		plain, err := DesECB解密(want, key, tc.pad)
		if err != nil || plain == nil || string(plain) != tc.plain {
			t.Errorf("DES 样本 %q 还原为 %q，期望 %q，错误 %v", tc.want, plain, tc.plain, err)
		}
	}
}

// TestDesECB解密 检查无效密钥、非整块、未知填充类型及损坏的填充均安全返回错误。
func TestDesECB解密(t *testing.T) {
	key := []byte("11111111")
	check := func(data []byte, err error) {
		t.Helper()
		if data != nil || err == nil {
			t.Errorf("期望 nil 和错误，得到 %x 和 %v", data, err)
		}
	}
	check(DesECB加密(key, key[:7], 0))
	check(DesECB解密(key, key[:7], 0))
	check(DesECB加密(key, key, 5))
	check(DesECB解密(key, key, 5))
	check(DesECB加密(key[:7], key, 0))
	check(DesECB解密(key[:7], key, 0))
	check(DesECB解密(key[:7], key, 1))
	check(DesECB解密(nil, key, 1))
	for _, raw := range []string{"1234567\x00", "1234567\xff", "1234567\x02"} {
		data, err := DesECB加密([]byte(raw), key, 0)
		testcheck.NoError(t, err)
		check(DesECB解密(data, key, 1))
	}
}
