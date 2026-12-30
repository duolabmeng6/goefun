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

// TestSha1加密 对照结构体和字符串的既有 SHA-1 摘要。
func TestSha1加密(t *testing.T) {
	if got := Sha1加密(&user{"派大星", "123456", 23}); got != "97386736e3ee4adee5ca595c78c12129f6032cad" {
		t.Errorf("结构体的 SHA-1 为 %s", got)
	}
	if got := Sha1加密("pibigstar"); got != "5b4c1c2a08ca85ddd031ef8627414f4cb2620b41" {
		t.Errorf("字符串的 SHA-1 为 %s", got)
	}
}

// TestSha1加密从文件 核对临时文件的 SHA-1 摘要和不存在路径的错误。
func TestSha1加密从文件(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.txt")
	testcheck.NoError(t, os.WriteFile(file, []byte("Hello Go Frame"), 0600))
	sum, err := Sha1加密从文件(file)
	if err != nil || sum != "8b05d3ba24b8d2374b8f5149d9f3fbada14ea984" {
		t.Errorf("摘要 %s，错误 %v", sum, err)
	}
	testcheck.Checkf(t, testcheck.ErrOf(Sha1加密从文件(file+".absent")) != nil, "文件缺失时应报错")
}
