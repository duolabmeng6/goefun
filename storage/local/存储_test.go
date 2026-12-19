package local

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/storage"
)

// checkDisk 依次验证写入、元数据、复制、移动、删除以及对应的对象状态。
func checkDisk(t *testing.T, disk storage.E文件储存接口) {
	t.Helper()
	data := []byte(strings.Repeat("x", 512))
	if err := disk.Put("a.txt", data); err != nil {
		t.Fatal(err)
	}
	if got, err := disk.Get("a.txt"); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("回读长度 %d，错误 %v", len(got), err)
	}
	if found, err := disk.Exists("a.txt"); err != nil || !found {
		t.Fatalf("文件应存在 %t，错误 %v", found, err)
	}
	if size, err := disk.Size("a.txt"); err != nil || size != 512 {
		t.Fatalf("字节数 %d，错误 %v", size, err)
	}
	if mime, err := disk.MimeType("a.txt"); err != nil || !strings.HasPrefix(mime, "text/plain") {
		t.Fatalf("类型 %s，错误 %v", mime, err)
	}
	if ok, err := disk.Copy("a.txt", "b.txt"); err != nil || !ok {
		t.Fatalf("复制 %t，错误 %v", ok, err)
	}
	if ok, err := disk.Move("b.txt", "c.txt"); err != nil || !ok {
		t.Fatalf("移动 %t，错误 %v", ok, err)
	}
	if got, err := disk.Get("c.txt"); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("移动后回读长度 %d，错误 %v", len(got), err)
	}
	names, err := disk.List("")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, []string{"a.txt", "c.txt"}) {
		t.Fatalf("文件列表 %v", names)
	}
	if err := disk.Delete("c.txt"); err != nil {
		t.Fatal(err)
	}
	if found, _ := disk.Exists("c.txt"); found {
		t.Error("删除后仍能找到目标")
	}
}

// Test本地文件储存器 在临时目录验证本地文件和缺失路径的语义。
func Test本地文件储存器(t *testing.T) {
	dir := t.TempDir()
	disk := New本地文件储存器(dir)
	checkDisk(t, disk)
	if v, err := disk.Size("missing"); err == nil || v != -1 {
		t.Errorf("缺失大小 %d，错误 %v", v, err)
	}
	if _, err := disk.List("missing"); err == nil {
		t.Error("目录不存在应报错")
	}
	if ok, err := disk.Move("missing", "dest"); ok || err == nil {
		t.Error("缺失源文件应返回移动错误")
	}
	if data, err := disk.Get("missing"); len(data) != 0 || err == nil {
		t.Errorf("缺失文件返回 %v，错误 %v", data, err)
	}
	if d := New本地文件储存器(""); d.root != "storage" {
		t.Errorf("默认目录 %q", d.root)
	}
}

// Test相对路径 检查嵌套目录、符号链接和越界路径，以及短文本媒体类型。
func Test相对路径(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "files")
	d := New本地文件储存器(dir)
	if err := d.Put("文档/说明.txt", "你好"); err != nil {
		t.Fatal(err)
	}
	if mime, err := d.MimeType("文档/说明.txt"); err != nil || !strings.HasPrefix(mime, "text/plain") {
		t.Fatalf("媒体类型 %s %v", mime, err)
	}
	if files, err := d.List("文档/"); err != nil || !reflect.DeepEqual(files, []string{"说明.txt"}) {
		t.Fatalf("目录 %v %v", files, err)
	}
	for _, key := range []string{"", ".", "..", "文档", "/绝对路径", "../other", "a/../other", "a\\b", "C:/x"} {
		if d.Put(key, "x") == nil || d.Delete(key) == nil {
			t.Errorf("允许修改 %q", key)
		}
		if _, err := d.Get(key); err == nil {
			t.Errorf("允许读取 %q", key)
		}
		if ok, err := d.Copy("文档/说明.txt", key); ok || err == nil {
			t.Errorf("允许复制到 %q", key)
		}
		if ok, err := d.Move(key, "x"); ok || err == nil {
			t.Errorf("允许从 %q 移动", key)
		}
	}
	if err := os.Symlink(root, filepath.Join(dir, "link")); err == nil {
		if err := d.Put("link/out", "x"); err == nil {
			t.Fatal("允许写入链接目录")
		}
	}
	if _, err := d.MimeType("missing"); err == nil {
		t.Fatal("文件不存在应报错")
	}
}
