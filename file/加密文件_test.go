package file_test

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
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
	h := file.E打开加密文件(path, file.E改读, file.E禁止读写, key)
	if h == 0 || !file.E写出文本(h, "你好") {
		panic("保存失败")
	}
	file.E关闭文件(h)
	h = file.E打开加密文件(path, file.E读入, file.E无限制, key)
	if h == 0 {
		panic("打开失败")
	}
	defer file.E关闭文件(h)
	fmt.Println(file.E读入文本(h))
	// Output: 你好
}

// TestEncryptedFiles 验证明文区和密文区、任意定位、错误密钥和不同长度的写回。
func TestEncryptedFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "留言.bin")
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		t.Fatal(err)
	}
	h := file.E打开加密文件(path, file.E改读, file.E无限制, key, 4)
	testcheck.Requiref(t, h != 0 && file.E取文件长度(h) == 0 && file.E写出文本(h, "HEAD", "一段不应出现在磁盘中的原文"), "无法创建受保护文件")
	testcheck.Requiref(t, file.E打开文件(path, file.E读写) == 0, "写入期间应独占文件")
	file.E关闭文件(h)
	first, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(first, []byte("HEAD")) || bytes.Contains(first, []byte("不应出现在磁盘")) {
		t.Fatal("明文区或密文区错误")
	}
	h = file.E打开加密文件(path, file.E读写, file.E无限制, key, 4)
	testcheck.Requiref(t, file.E移到文件首(h) && file.E写出文本(h, "HEAD"), "覆盖失败")
	file.E关闭文件(h)
	second, err := os.ReadFile(path)
	testcheck.Requiref(t, err == nil && !bytes.Equal(first, second), "两次加密不能复用随机数")
	h = file.E打开加密文件(path, file.E读写, file.E无限制, key, 4)
	if !file.E移动读写位置(h, 4) || !file.E插入文本(h, "甲") || file.E读入文本(h, 3) != "甲" || !file.E删除数据(h, 200) || file.E取文件长度(h) != 7 {
		t.Fatal("编辑后长度或内容错误")
	}
	file.E关闭文件(h)
	original, err := os.ReadFile(path)
	testcheck.NoError(t, err)
	bad := key
	bad[0] ^= 1
	if file.E打开加密文件(path, file.E重写, file.E无限制, bad, 4) != 0 || file.E打开加密文件(path, file.E读写, file.E无限制, key, 3) != 0 {
		t.Fatal("错误密钥或明文区长度被接受")
	}
	testcheck.Requiref(t, bytes.Equal(original, file.E读入文件(path)), "验证失败改动了文件")
	for _, i := range []int{0, 4, 20, len(original) - 1} {
		b := bytes.Clone(original)
		b[i] ^= 1
		testcheck.NoError(t, os.WriteFile(path, b, 0600))
		if file.E打开加密文件(path, file.E改读, file.E无限制, key, 4) != 0 {
			t.Fatalf("未拒绝第 %d 字节遭修改的文件", i)
		}
	}
	testcheck.NoError(t, os.WriteFile(path, original, 0600))
	h = file.E打开加密文件(path, file.E读入, file.E无限制, key, 4)
	testcheck.Requiref(t, h != 0 && file.E读入文本(h) == "HEAD甲" && !file.E写出文本(h, "x"), "重新打开或只读权限错误")
	file.E关闭文件(h)
	h = file.E打开加密文件(path, file.E重写, file.E无限制, key, 4)
	testcheck.Requiref(t, h != 0 && file.E取文件长度(h) == 0 && file.E写出文本(h, "Hi"), "经验证后重写失败")
	file.E关闭文件(h)
	h = file.E打开加密文件(path, file.E读入, file.E无限制, key, 4)
	defer file.E关闭文件(h)
	testcheck.Requiref(t, file.E读入文本(h) == "Hi", "内容短于明文区时读回错误")
}

// TestInvalidEncryptionOptions 未指定有效密钥或提供未知原文件时应在写入前失败。
func TestInvalidEncryptionOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "数据")
	key := [32]byte{1}
	var nilKey func([16]byte) [32]byte
	if file.E打开加密文件(path, file.E改读, file.E无限制, [32]byte{}) != 0 || file.E打开加密文件(path, file.E改读, file.E无限制, nilKey) != 0 || file.E打开加密文件(path, file.E改读, file.E无限制, key, -1) != 0 || file.E文件是否存在(path) {
		t.Fatal("无效参数创建了文件")
	}
	testcheck.NoError(t, os.WriteFile(path, []byte("已有数据"), 0600))
	if file.E打开加密文件(path, file.E重写, file.E无限制, key) != 0 || file.E读入文本(path) != "已有数据" {
		t.Fatal("不应将未知文件当作空文件")
	}
}
