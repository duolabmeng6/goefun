package local_test

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/file"
	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// Test内容识别属性 使用实际有效字节数与标准库比较，短文件不应因补零被识别为二进制内容。
func Test内容识别属性(t *testing.T) {
	root := t.TempDir()
	store := local.New本地文件储存器(root)
	const key = "多层/文件.txt"
	for _, n := range []int{0, 1, 3, 17, 511, 512, 513, 4096} {
		for _, b := range []byte{0, 26, 65, 0xff} {
			buf := bytes.Repeat([]byte{b}, n)
			want := ""
			if n > 0 {
				want = http.DetectContentType(buf)
			}
			if err := store.Put(key, buf); err != nil {
				t.Fatal(err)
			}
			got, err := store.MimeType(key)
			plain := file.E取文件Mime(filepath.Join(root, key))
			if err != nil || got != want || plain != want {
				t.Fatalf("长度 %d 字节 %d，得到 %q %q 错误 %v，期望 %q", n, b, got, plain, err, want)
			}
		}
	}
}

// Test分量隔离属性 在路径的每个深度放入指向目录外的链接，确认读写、删除及移动均不跟随。
func Test分量隔离属性(t *testing.T) {
	base := t.TempDir()
	root, outside := filepath.Join(base, "目录"), filepath.Join(base, "保留")
	guard := filepath.Join(outside, "内容")
	if err := file.E写到文件(guard, []byte("目录外")); err != nil {
		t.Fatal(err)
	}
	store := local.New本地文件储存器(root)
	if err := store.Put("原始", "目录内"); err != nil {
		t.Fatal(err)
	}
	for depth := 0; depth <= 5; depth++ {
		link := fmt.Sprintf("%s链接%d", strings.Repeat("子目录/", depth), depth)
		path := filepath.Join(root, link)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, path); err != nil {
			t.Skipf("文件系统不支持符号链接 %v", err)
		}
		key := link + "/内容"
		if store.Put(key, "覆盖") == nil || store.Delete(key) == nil {
			t.Fatal("允许修改目录外文件")
		}
		if _, err := store.Get(key); err == nil {
			t.Fatal("允许读取目录外文件")
		}
		if _, err := store.List(link); err == nil {
			t.Fatal("允许列出目录外文件")
		}
		if ok, err := store.Copy("原始", key); ok || err == nil {
			t.Fatal("允许复制到目录外")
		}
		if ok, err := store.Move(key, "原始"); ok || err == nil {
			t.Fatal("允许从目录外移入")
		}
		if got, err := os.ReadFile(guard); err != nil || string(got) != "目录外" {
			t.Fatal("目录外内容改变")
		}
		if got, err := store.Get("原始"); err != nil || string(got) != "目录内" {
			t.Fatal("原始内容改变")
		}
	}
}
