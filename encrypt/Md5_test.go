// Copyright 2019 gf Author(https://github.com/gogf/gf). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package encrypt

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/crypto/gmd5"
	"github.com/gogf/gf/test/gtest"
)

var (
	s = "pibigstar"
	// online generated MD5 value
	result = "d175a1ff66aedde64344785f7f7a3df8"
)

type user2 struct {
	name     string
	password string
	age      int
}

// TestEncryptmd5 对照多种输入类型的既有 MD5 摘要。
func TestEncryptmd5(t *testing.T) {
	gtest.Case(t, func() {
		encryptString, _ := Md5加密(s)
		gtest.Assert(encryptString, result)

		result := "1427562bb29f88a1161590b76398ab72"
		encrypt, _ := Md5加密(123456)
		gtest.AssertEQ(encrypt, result)
	})

	gtest.Case(t, func() {
		user2 := &user2{
			name:     "派大星",
			password: "123456",
			age:      23,
		}
		result := "70917ebce8bd2f78c736cda63870fb39"
		encrypt, _ := Md5加密(user2)
		gtest.AssertEQ(encrypt, result)
	})
}

// TestEncryptString 校验底层字符串摘要与已知值一致。
func TestEncryptString(t *testing.T) {
	gtest.Case(t, func() {
		encryptString, _ := gmd5.EncryptString(s)
		gtest.Assert(encryptString, result)
	})
}

// TestEncryptFilemd5 核对临时文件的 MD5 摘要和不存在路径的错误。
func TestEncryptFilemd5(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(file, []byte("Hello Go Frame"), 0600); err != nil {
		t.Fatal(err)
	}
	sum, err := Md5加密从文件(file)
	if err != nil || sum != "e6e6e1cd41895beebff16d5452dfce12" {
		t.Errorf("摘要 %s，错误 %v", sum, err)
	}
	if _, err := Md5加密从文件(file + ".absent"); err == nil {
		t.Errorf("文件缺失时应报错")
	}
}
