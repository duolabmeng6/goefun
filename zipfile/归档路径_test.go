package zipfile_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/zipfile"
)

// makeArchive 用未压缩的成员生成测试数据，便于按原始字节破坏校验和。
func makeArchive(t *testing.T, names ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range names {
		out, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(name, "/") {
			if _, err := io.WriteString(out, "zip"); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Test多路径归档 保留输入顺序、目录名、空目录和历史前缀拼接规则。
func Test多路径归档(t *testing.T) {
	root := filepath.Join(t.TempDir(), "文档")
	for _, dir := range []string{"a", "空"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a.txt", "a/data.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("zip"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	input := " " + root + " , " + sourceFile(t) + " "
	for _, tc := range []struct {
		prefix string
		want   []string
	}{
		{"", []string{"文档/a/", "文档/a.txt", "文档/a/data.txt", "文档/空/", "data.txt"}},
		{"p\\q/", []string{"p/q/a/", "p/q/a.txt", "p/q//a/data.txt", "p/q/空/", "p/q/data.txt"}},
	} {
		var b bytes.Buffer
		if err := zipfile.Zip压缩到io(input, &b, tc.prefix, "忽略"); err != nil {
			t.Fatal(err)
		}
		r, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range r.File {
			got = append(got, f.Name)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("归档成员 %v，期望 %v", got, tc.want)
		}
		dir := t.TempDir()
		if err := zipfile.Zip解压从数据(b.Bytes(), dir, tc.prefix); err != nil {
			t.Fatal(err)
		}
		readNote(t, dir)
	}
}

// Test前缀筛选 跳过较短的成员，按字面截取，允许没有匹配项。
func Test前缀筛选(t *testing.T) {
	data := makeArchive(t, "a", "docs/", "docs/a/", "docs/a/data.txt", "docstatic/data.txt")
	for _, tc := range []struct{ prefix, dir string }{
		{"docs/", "a"}, {"docs\\", "a"}, {"do", "cs/a"}, {"docs", "tatic"}, {"比所有成员都长的前缀", ""},
	} {
		dst := filepath.Join(t.TempDir(), "解压")
		if err := zipfile.Zip解压从数据(data, dst, tc.prefix, "忽略"); err != nil {
			t.Fatal(err)
		}
		if tc.dir != "" {
			readNote(t, filepath.Join(dst, tc.dir))
		} else if entries, err := os.ReadDir(dst); err != nil || len(entries) != 0 {
			t.Fatalf("无匹配时应生成空目录，得到 %v，错误 %v", entries, err)
		}
	}
}

// Test解压路径边界 检查原路径及去掉前缀后才出现的上级目录。
func Test解压路径边界(t *testing.T) {
	for _, tc := range []struct{ name, prefix string }{
		{"../data.txt", ""}, {"..\\data.txt", ""}, {"x/../../data.txt", "x/"}, {"x../data.txt", "x"},
		{"/data.txt", ""}, {"C:\\data.txt", ""}, {"\\\\host\\data.txt", ""},
	} {
		parent := t.TempDir()
		dst := filepath.Join(parent, "解压")
		if err := zipfile.Zip解压从数据(makeArchive(t, tc.name), dst, tc.prefix); !errors.Is(err, zip.ErrInsecurePath) {
			t.Fatalf("路径 %q 前缀 %q，错误 %v", tc.name, tc.prefix, err)
		}
		if _, err := os.Stat(filepath.Join(parent, "data.txt")); !os.IsNotExist(err) {
			t.Fatal("写到了目标目录之外")
		}
	}
}

// Test解压拒绝已有符号链接 目标本身、中间目录和文件都不能借链接覆盖外部文件。
func Test解压拒绝已有符号链接(t *testing.T) {
	outside := sourceFile(t)
	for _, tc := range []struct{ link, target, member string }{
		{"", filepath.Dir(outside), "data.txt"}, {"a", filepath.Dir(outside), "a/data.txt"}, {"a", outside, "a"},
	} {
		root := t.TempDir()
		dst := filepath.Join(root, "out")
		if tc.link != "" {
			if err := os.Mkdir(dst, 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(tc.target, filepath.Join(dst, tc.link)); err != nil {
			t.Skipf("无法创建符号链接 %v", err)
		}
		if err := os.WriteFile(outside, []byte("保留"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := zipfile.Zip解压从数据(makeArchive(t, tc.member), dst); !errors.Is(err, zip.ErrInsecurePath) {
			t.Fatalf("链接 %q 未被拒绝 %v", tc.link, err)
		}
		if b, err := os.ReadFile(outside); err != nil || string(b) != "保留" {
			t.Fatalf("外部文件被改变 %q，错误 %v", b, err)
		}
	}
}

// Test损坏成员不替换旧文件 校验失败不截断原件，也不遗留临时数据。
func Test损坏成员不替换旧文件(t *testing.T) {
	old := sourceFile(t)
	data := makeArchive(t, "data.txt")
	data[bytes.Index(data, []byte("zip"))] ^= 1
	dir := filepath.Dir(old)
	if err := zipfile.Zip解压从数据(data, dir); !errors.Is(err, zip.ErrChecksum) {
		t.Fatalf("校验错误 %v", err)
	}
	readNote(t, dir)
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatalf("残留文件 %v，错误 %v", files, err)
	}
}

// Test压缩符号链接 允许同目录下的别名，但递归指回自身应报错。
func Test压缩符号链接(t *testing.T) {
	src := sourceFile(t)
	root := filepath.Dir(src)
	if err := os.Symlink(src, filepath.Join(root, "副本")); err != nil {
		t.Skipf("无法创建符号链接 %v", err)
	}
	var b bytes.Buffer
	if err := zipfile.Zip压缩到io(root, &b); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := zipfile.Zip解压从数据(b.Bytes(), dir); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, filepath.Base(root), "副本")); err != nil || string(got) != "zip" {
		t.Fatalf("链接内容 %q，错误 %v", got, err)
	}
	if err := os.Symlink(root, filepath.Join(root, "循环")); err != nil {
		t.Skipf("无法创建目录符号链接 %v", err)
	}
	if err := zipfile.Zip压缩到io(root, io.Discard); err == nil {
		t.Fatal("未拒绝循环目录")
	}
}

// Test解压硬链接与只读文件 更新普通文件时不改变硬链接另一端，也不绕过只读模式。
func Test解压硬链接与只读文件(t *testing.T) {
	outside := sourceFile(t)
	if err := os.WriteFile(outside, []byte("保留"), 0600); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	target := filepath.Join(dst, "data.txt")
	if err := os.Link(outside, target); err != nil {
		t.Skipf("无法创建硬链接 %v", err)
	}
	data := makeArchive(t, "data.txt")
	if err := zipfile.Zip解压从数据(data, dst); err != nil {
		t.Fatal(err)
	}
	readNote(t, dst)
	if b, err := os.ReadFile(outside); err != nil || string(b) != "保留" {
		t.Fatalf("硬链接另一端被改变 %q，错误 %v", b, err)
	}
	if err := os.Chmod(target, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(target, 0600)
	if err := zipfile.Zip解压从数据(data, dst); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("只读文件未被保护 %v", err)
	}
}

// Test输出位于输入目录 临时归档不得被打包到自身。
func Test输出位于输入目录(t *testing.T) {
	dir := filepath.Dir(sourceFile(t))
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
	dst := filepath.Join(dir, "out.zip")
	if err := zipfile.Zip压缩到文件(dir, dst); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != filepath.Base(dir)+"/data.txt" {
		t.Fatalf("归档成员 %v", r.File)
	}
	if err := zipfile.Zip压缩到io("missing-relative-input.zip", io.Discard); err == nil {
		t.Fatal("相对路径不存在应报错")
	}
	if err := zipfile.Zip压缩到io(dir, nil); err == nil {
		t.Fatal("空输出流应报错")
	}
}
