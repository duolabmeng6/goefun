package storage

import (
	"bytes"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// checkDisk 依次验证写入、元数据、复制、移动、删除以及对应的对象状态。
func checkDisk(t *testing.T, disk 文件储存接口) {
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
	if v, err := disk.Size("missing"); err != nil || v != -1 {
		t.Errorf("缺失大小 %d，错误 %v", v, err)
	}
	if _, err := disk.List("missing"); err == nil {
		t.Error("目录不存在应报错")
	}
	if ok, err := disk.Move("missing", "dest"); ok || err == nil {
		t.Error("缺失源文件应返回移动错误")
	}
	if data, err := disk.Get("missing"); len(data) != 0 || err != nil {
		t.Errorf("缺失文件返回 %v，错误 %v", data, err)
	}
	if d := New本地文件储存器(""); d.存储路径 != "./storage/" {
		t.Errorf("默认目录 %q", d.存储路径)
	}
}

// Test文件储存类 检查共享注册、选择隔离、后端转发和中文操作方法。
func Test文件储存类(t *testing.T) {
	disk := New文件储存类("main")
	second := disk.Disk("second")
	disk.设置储存器("main", New本地文件储存器(t.TempDir())).设置储存器("second", New本地文件储存器(t.TempDir()))
	checkDisk(t, disk)
	if ok, err := second.Exists("a.txt"); ok || err != nil {
		t.Fatalf("另一个目录不应有文件 %t，错误 %v", ok, err)
	}
	if err := second.E保存文件("icon.png", []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}); err != nil {
		t.Fatal(err)
	}
	other := disk.E储存器("second")
	if value, err := other.E获取文件("icon.png"); err != nil || len(value) != 8 || value[0] != 0x89 {
		t.Fatal("图标内容与保存前不符")
	}
	if value, err := other.E获取文件类型("icon.png"); err != nil || value != "image/png" {
		t.Fatalf("类型 %s，错误 %v", value, err)
	}
	if n, err := other.E获取文件大小("icon.png"); err != nil || n != 8 {
		t.Fatalf("大小 %d，错误 %v", n, err)
	}
	if ok, err := other.E复制文件("icon.png", "copy.png"); !ok || err != nil {
		t.Fatalf("复制失败 %v", err)
	}
	if ok, err := other.E移动文件("copy.png", "new.png"); !ok || err != nil {
		t.Fatalf("移动失败 %v", err)
	}
	if err := other.E删除文件("new.png"); err != nil {
		t.Fatal(err)
	}
	if ok, err := other.E文件是否存在("new.png"); ok || err != nil {
		t.Fatal("目标未删除")
	}
	if names, err := other.E获取文件列表(""); err != nil || !reflect.DeepEqual(names, []string{"icon.png"}) {
		t.Fatalf("列表 %v，错误 %v", names, err)
	}
}

// Test文件储存类_未注册 只有实际访问未注册后端时才触发明确的 panic。
func Test文件储存类_未注册(t *testing.T) {
	disk := New文件储存类("missing")
	defer func() {
		if v := recover(); v != "没有设置储存器" {
			t.Errorf("预期未注册提示，得到 %v", v)
		}
	}()
	disk.Exists("demo")
}
