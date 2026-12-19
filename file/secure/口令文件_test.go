package secure_test

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/file/secure"
)

// 使用临时口令，保留前四个字节供文件识别。
func ExampleE打开加密文件() {
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "笔记.bin")
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		panic(err)
	}
	password := base64.StdEncoding.EncodeToString(random[:])
	h := secure.E打开加密文件(path, file.E改读, file.E禁止读写, password, 4)
	if h == 0 {
		panic("无法创建文件")
	}
	defer file.E关闭文件(h)
	if !file.E写出文本(h, "NOTE", "正文") || !file.E移动读写位置(h, 4) {
		panic("写入失败")
	}
	fmt.Println(file.E读入文本(h))
	// Output: 正文
}

// TestPasswordFile 确认空口令与错误口令被拒绝，正确口令可以读回原文。
func TestPasswordFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "记录")
	if secure.E打开加密文件(path, file.E改读, file.E禁止读写, "") != 0 || file.E文件是否存在(path) {
		t.Fatal("空口令不应创建文件")
	}
	h := secure.E打开加密文件(path, file.E改读, file.E禁止读写, "只用于本地测试的口令")
	if h == 0 || !file.E写出数据(h, "记录", 7) {
		t.Fatal("无法创建文件")
	}
	file.E关闭文件(h)
	if secure.E打开加密文件(path, file.E重写, file.E禁止读写, "错误口令") != 0 {
		t.Fatal("错误口令可以重写")
	}
	h = secure.E打开加密文件(path, file.E读入, file.E无限制, "只用于本地测试的口令")
	defer file.E关闭文件(h)
	var name string
	var number int
	if !file.E读入数据(h, &name, &number) || name != "记录" || number != 7 {
		t.Fatal("口令文件读回错误")
	}
}
