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

	"github.com/gogf/gf/test/gtest"
)

type user struct {
	name     string
	password string
	age      int
}

// TestEncryptsha1 对照结构体和字符串的既有 SHA-1 摘要。
func TestEncryptsha1(t *testing.T) {
	gtest.Case(t, func() {
		user := &user{
			name:     "派大星",
			password: "123456",
			age:      23,
		}
		result := "97386736e3ee4adee5ca595c78c12129f6032cad"
		encrypt := Sha1加密(user)
		gtest.AssertEQ(encrypt, result)
	})
	gtest.Case(t, func() {
		result := "5b4c1c2a08ca85ddd031ef8627414f4cb2620b41"
		s := Sha1加密("pibigstar")
		gtest.AssertEQ(s, result)
	})
}

// TestEncryptFile 核对临时文件的 SHA-1 摘要和不存在路径的错误。
func TestEncryptFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(file, []byte("Hello Go Frame"), 0600); err != nil {
		t.Fatal(err)
	}
	sum, err := Sha1加密从文件(file)
	if err != nil || sum != "8b05d3ba24b8d2374b8f5149d9f3fbada14ea984" {
		t.Errorf("摘要 %s，错误 %v", sum, err)
	}
	if _, err := Sha1加密从文件(file + ".absent"); err == nil {
		t.Errorf("文件缺失时应报错")
	}
}
