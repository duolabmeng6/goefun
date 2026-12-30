package core_test

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/core"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 用随机密钥创建新文件，关闭后用同一密钥再打开。
func ExampleE打开加密文件() {
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "留言.bin")
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		panic(err)
	}
	h := core.E打开加密文件(path, core.E改读, core.E禁止读写, key)
	if h == 0 || !core.E写出文本(h, "你好") {
		panic("保存失败")
	}
	core.E关闭文件(h)
	h = core.E打开加密文件(path, core.E读入, core.E无限制, key)
	if h == 0 {
		panic("打开失败")
	}
	defer core.E关闭文件(h)
	fmt.Println(core.E读入文本(h))
	// Output: 你好
}

// TestEncryptedEntry 在统一入口创建文件后检查明文长度和读写位置。
func TestEncryptedEntry(t *testing.T) {
	var key [32]byte
	testcheck.NoError(t, testcheck.ErrOf(rand.Read(key[:])))
	path := filepath.Join(t.TempDir(), "留言.bin")
	h := core.E打开加密文件(path, core.E改读, core.E禁止读写, key)
	defer core.E关闭文件(h)
	if h == 0 || !core.E写出文本(h, "内容") || core.E取文件长度(h) != 6 || !core.E移到文件首(h) || core.E读入文本(h) != "内容" {
		t.Fatal("加密文件读写失败")
	}
}
