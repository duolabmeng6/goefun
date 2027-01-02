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

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

type user struct {
	name     string
	password string
	age      int
}

// TestMd5加密 对照多种输入类型的既有 MD5 摘要。
func TestMd5加密(t *testing.T) {
	for _, tc := range []struct {
		input any
		want  string
	}{
		{"pibigstar", "d175a1ff66aedde64344785f7f7a3df8"},
		{123456, "1427562bb29f88a1161590b76398ab72"},
		{&user{"派大星", "123456", 23}, "70917ebce8bd2f78c736cda63870fb39"},
	} {
		if got, err := Md5加密(tc.input); err != nil || got != tc.want {
			t.Errorf("%T 的 MD5 为 %s，期望 %s，错误 %v", tc.input, got, tc.want, err)
		}
	}
}

// TestMd5加密从文件 核对临时文件的 MD5 摘要和不存在路径的错误。
func TestMd5加密从文件(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.txt")
	testcheck.NoError(t, os.WriteFile(file, []byte("Hello Go Frame"), 0600))
	sum, err := Md5加密从文件(file)
	testcheck.Checkf(t, err == nil && sum == "e6e6e1cd41895beebff16d5452dfce12", "摘要 %s，错误 %v", sum, err)
	for _, path := range []string{file + ".absent", filepath.Dir(file)} {
		if got, err := Md5加密从文件(path); got != "" || err == nil {
			t.Errorf("无效文件 %q 应返回空摘要和错误，得到 %q 和 %v", path, got, err)
		}
	}
}
