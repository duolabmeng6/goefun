package zipfile_test

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/zipfile"
)

// sourceFile 返回一个仅在当前用例内存在的文件。
func sourceFile(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "data.txt")
	if err := os.WriteFile(name, []byte("zip"), 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

// readNote 核对解压出的文件及内容。
func readNote(t *testing.T, dir string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "data.txt"))
	if err != nil || string(data) != "zip" {
		t.Fatalf("解压数据 %q，错误 %v", data, err)
	}
}

// TestZip压缩到文件 用标准库验证写出的归档路径。
func TestZip压缩到文件(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "test.zip")
	if err := zipfile.Zip压缩到文件(sourceFile(t), archive, "docs"); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != "docs/data.txt" {
		t.Fatalf("归档成员 %v", r.File)
	}
}

// TestZip压缩到io 验证文件和缺失路径的返回状态。
func TestZip压缩到io(t *testing.T) {
	var b bytes.Buffer
	if err := zipfile.Zip压缩到io(sourceFile(t), &b); err != nil {
		t.Fatal(err)
	}
	if _, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len())); err != nil {
		t.Fatal(err)
	}
	if err := zipfile.Zip压缩到io(filepath.Join(t.TempDir(), "missing"), io.Discard); err == nil {
		t.Fatal("不存在的文件应返回错误")
	}
}

// TestZip解压从文件 读取标准库创建的归档，检查内容与无效输入。
func TestZip解压从文件(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.Create("data.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "zip"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "test.zip")
	if err := os.WriteFile(name, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := zipfile.Zip解压从文件(name, dir); err != nil {
		t.Fatal(err)
	}
	readNote(t, dir)
	if err := zipfile.Zip解压从文件(name+".missing", dir); err == nil {
		t.Fatal("无效输入应报错")
	}
}

// TestZip解压从数据 读取标准库创建的归档，检查内容与无效输入。
func TestZip解压从数据(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.Create("data.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "zip"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipfile.Zip解压从数据(b.Bytes(), dir); err != nil {
		t.Fatal(err)
	}
	readNote(t, dir)
	if err := zipfile.Zip解压从数据([]byte("broken"), dir); err == nil {
		t.Fatal("无效输入应报错")
	}
}
