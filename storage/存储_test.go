package storage

import (
	"bytes"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// checkDisk 依次验证写入、元数据、复制、移动、删除以及对应的对象状态。
func checkDisk(t *testing.T, disk E文件储存接口) {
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

// Test文件储存类 检查共享注册、选择隔离、后端转发和中文操作方法。
func Test文件储存类(t *testing.T) {
	disk := New文件储存类("main")
	second := disk.Disk("second")
	disk.E设置储存器("main", local.New本地文件储存器(t.TempDir())).E设置储存器("second", local.New本地文件储存器(t.TempDir()))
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

// Test文件储存类_未注册 检查各类操作遇到空注册表时能返回错误，取消注册后不再访问后端。
func Test文件储存类_未注册(t *testing.T) {
	c := New文件储存类("missing")
	c.E设置储存器("missing", local.New本地文件储存器(t.TempDir())).E设置储存器("missing", nil)
	if c.Put("a", "x") == nil || c.Delete("a") == nil {
		t.Fatal("未设置后端时写入或删除成功")
	}
	if _, err := c.Get("a"); err == nil {
		t.Fatal("读取未报错")
	}
	if _, err := c.Copy("a", "b"); err == nil {
		t.Fatal("复制未报错")
	}
	if _, err := c.Move("a", "b"); err == nil {
		t.Fatal("移动未报错")
	}
	if _, err := c.Exists("a"); err == nil {
		t.Fatal("查询未报错")
	}
	if _, err := c.Size("a"); err == nil {
		t.Fatal("大小未报错")
	}
	if _, err := c.List(""); err == nil {
		t.Fatal("枚举未报错")
	}
	if _, err := c.MimeType("a"); err == nil {
		t.Fatal("类型未报错")
	}
}

// Test并发选择 验证后端切换不改变旧的选择器，访问时可并发替换注册。
func Test并发选择(t *testing.T) {
	d := local.New本地文件储存器(t.TempDir())
	c := New文件储存类("a").E设置储存器("a", d)
	other := c.Disk("b")
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); other.E设置储存器("a", d) }()
		go func() {
			defer wg.Done()
			if _, err := c.Exists("x"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if _, err := other.Exists("x"); err == nil {
		t.Fatal("选择被改动")
	}
}
