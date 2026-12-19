package qiniu

import (
	"bytes"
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
