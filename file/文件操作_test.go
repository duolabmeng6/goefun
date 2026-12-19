package file_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v3/file"
)

// fixtureFile 在当前用例的临时目录创建一份可独立修改的文件。
func fixtureFile(t *testing.T, data string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "示例.txt")
	if err := os.WriteFile(name, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

// checkFile 从标准库读回文件，避免被测读写函数相互掩盖错误。
func checkFile(t *testing.T, name, want string) {
	t.Helper()
	if data, err := os.ReadFile(name); err != nil || string(data) != want {
		t.Fatalf("内容 %q，期望 %q，读取错误 %v", data, want, err)
	}
}

// TestE读入文件 验证二进制文件与打开失败时的结果。
func TestE读入文件(t *testing.T) {
	name := fixtureFile(t, "\x00\xff")
	if got := file.E读入文件(name); !bytes.Equal(got, []byte{0, 255}) {
		t.Fatalf("字节 %x", got)
	}
	if got := file.E读入文件(name + ".missing"); got != nil {
		t.Fatalf("缺失文件返回 %x", got)
	}
}

// TestE读入文本 验证换行符保持原样，文件不存在时得到空串。
func TestE读入文本(t *testing.T) {
	name := fixtureFile(t, "第一行\r\n第二行")
	if got := file.E读入文本(name); got != "第一行\r\n第二行" {
		t.Fatalf("读取结果 %q", got)
	}
	if got := file.E读入文本(name + ".missing"); got != "" {
		t.Fatalf("缺失文件返回 %q", got)
	}
}

// TestE取当前目录 与系统当前工作目录比较。
func TestE取当前目录(t *testing.T) {
	want, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got := file.E取当前目录(); got != want {
		t.Fatalf("目录 %q，期望 %q", got, want)
	}
}

// TestE置当前目录 验证目标不存在时不会改变工作目录。
func TestE置当前目录(t *testing.T) {
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := file.E置当前目录(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("切换到不存在的目录成功")
	}
	if after, err := os.Getwd(); err != nil || before != after {
		t.Fatalf("当前目录 %q，错误 %v", after, err)
	}
}

// TestE创建目录 检查新建目录与重复创建的区别。
func TestE创建目录(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a")
	if err := file.E创建目录(dir); err != nil {
		t.Fatal(err)
	}
	if err := file.E创建目录(dir); !os.IsExist(err) {
		t.Fatalf("重复创建得到 %v", err)
	}
}

// TestE创建目录多级 检查已存在的目录及被普通文件阻挡的路径。
func TestE创建目录多级(t *testing.T) {
	if err := file.E创建目录多级(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if err := file.E创建目录多级(filepath.Join(fixtureFile(t, "数据"), "a")); err == nil {
		t.Fatal("意外在文件下建立目录")
	}
}

// TestE删除目录 检查递归删除和重复删除。
func TestE删除目录(t *testing.T) {
	name := fixtureFile(t, "记录")
	dir := filepath.Dir(name)
	if err := file.E删除目录(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatalf("删除后仍能访问文件，错误 %v", err)
	}
	if err := file.E删除目录(dir); err != nil {
		t.Fatal(err)
	}
}

// TestE复制文件 核对源和目标的内容，以及缺失源文件的错误。
func TestE复制文件(t *testing.T) {
	src := fixtureFile(t, "新")
	dst := fixtureFile(t, "旧内容")
	if err := file.E复制文件(src, dst); err != nil {
		t.Fatal(err)
	}
	checkFile(t, src, "新")
	checkFile(t, dst, "新")
	if err := file.E复制文件(src+".missing", dst); err == nil {
		t.Fatal("源文件不存在时应失败")
	}
}

// TestE文件更名 核对源和目标的内容，以及缺失源文件的错误。
func TestE文件更名(t *testing.T) {
	src := fixtureFile(t, "新")
	dst := filepath.Join(t.TempDir(), "target")
	if err := file.E文件更名(src, dst); err != nil {
		t.Fatal(err)
	}
	checkFile(t, dst, "新")
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("原路径仍存在，错误 %v", err)
	}
	if err := file.E文件更名(src+".missing", dst); err == nil {
		t.Fatal("源文件不存在时应失败")
	}
}

// TestE移动文件 核对源和目标的内容，以及缺失源文件的错误。
func TestE移动文件(t *testing.T) {
	src := fixtureFile(t, "新")
	dst := filepath.Join(t.TempDir(), "target")
	if err := file.E移动文件(src, dst); err != nil {
		t.Fatal(err)
	}
	checkFile(t, dst, "新")
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("原路径仍存在，错误 %v", err)
	}
	if err := file.E移动文件(src+".missing", dst); err == nil {
		t.Fatal("源文件不存在时应失败")
	}
}

// TestE复制目录 验证子目录结构、内容及源目录缺失的错误。
func TestE复制目录(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(src, "a"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "a", "b"), []byte("数据"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := file.E复制目录(src, dst); err != nil {
		t.Fatal(err)
	}
	checkFile(t, filepath.Join(dst, "a", "b"), "数据")
	if err := file.E复制目录(filepath.Join(src, "missing"), dst); err == nil {
		t.Fatal("缺失源目录应返回错误")
	}
}

// TestE删除文件 验证再次删除时返回不存在错误。
func TestE删除文件(t *testing.T) {
	name := fixtureFile(t, "")
	if err := file.E删除文件(name); err != nil {
		t.Fatal(err)
	}
	if err := file.E删除文件(name); !os.IsNotExist(err) {
		t.Fatalf("再次删除得到 %v", err)
	}
}

// TestE文件删除 检查删除结果能区分成功和失败。
func TestE文件删除(t *testing.T) {
	name := fixtureFile(t, "")
	if !file.E文件删除(name) || file.E文件删除(name) {
		t.Fatal("连续两次删除应先成功后失败")
	}
}

// TestE文件是否存在 验证目录与缺失路径。
func TestE文件是否存在(t *testing.T) {
	dir := t.TempDir()
	if !file.E文件是否存在(dir) || file.E文件是否存在(filepath.Join(dir, "missing")) {
		t.Fatal("文件存在性判断错误")
	}
}

// TestE取文件尺寸 核对空文件和不存在的文件。
func TestE取文件尺寸(t *testing.T) {
	name := fixtureFile(t, "")
	if got := file.E取文件尺寸(name); got != 0 {
		t.Fatalf("空文件大小 %d", got)
	}
	if got := file.E取文件尺寸(name + ".missing"); got != -1 {
		t.Fatalf("查询失败返回 %d", got)
	}
}

// TestE取临时文件名 检查显式指定目录时文件句柄的实际位置。
func TestE取临时文件名(t *testing.T) {
	dir := t.TempDir()
	f, _, err := file.E取临时文件名(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if filepath.Dir(f.Name()) != dir {
		t.Fatalf("路径 %q 不在 %q 下", f.Name(), dir)
	}
	if info, err := f.Stat(); err != nil || info.Size() != 0 {
		t.Fatalf("临时文件 %v，错误 %v", info, err)
	}
}

// TestE文件枚举 验证追加、递归、路径和非法目录的处理。
func TestE文件枚举(t *testing.T) {
	dir := filepath.ToSlash(t.TempDir())
	if err := os.MkdirAll(dir+"/a/b", 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"/a/b/c.txt", "/d.jpg", "/z.TXT"} {
		if err := os.WriteFile(dir+f, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"已有"}
	if err := file.E文件枚举(dir, ".txt|.jpg", &names, true, true); err != nil {
		t.Fatal(err)
	}
	if got, want := names, []string{"已有", dir + "/a/b/c.txt", dir + "/d.jpg"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if err := file.E文件枚举(dir+"/missing", ".txt|.jpg", &names, true, false); err == nil {
		t.Fatal("应报告目录不存在")
	}
	var all []string
	if err := file.E文件枚举(dir, "", &all, false, false); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(all, []string{"d.jpg", "z.TXT"}) {
		t.Fatalf("根目录文件 %q", all)
	}
}

// TestE目录枚举子目录 验证追加、递归、路径和非法目录的处理。
func TestE目录枚举子目录(t *testing.T) {
	dir := filepath.ToSlash(t.TempDir())
	if err := os.MkdirAll(dir+"/a/b", 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"/a/b/c.txt", "/d.jpg", "/z.TXT"} {
		if err := os.WriteFile(dir+f, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"已有"}
	if err := file.E目录枚举子目录(dir, &names, true, true); err != nil {
		t.Fatal(err)
	}
	if got, want := names, []string{"已有", dir + "/a", dir + "/a/b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if err := file.E目录枚举子目录(dir+"/missing", &names, true, false); err == nil {
		t.Fatal("应报告目录不存在")
	}
}

// TestE文件写出 验证字节切片覆盖及父目录自动创建。
func TestE文件写出(t *testing.T) {
	name := filepath.ToSlash(filepath.Join(t.TempDir(), "a", "b"))
	if err := file.E文件写出(name, []byte{0, 1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := file.E文件写出(name, []byte{1}); err != nil {
		t.Fatal(err)
	}
	checkFile(t, name, string([]byte{1}))
}

// TestE文件追加文本 确认连续追加保留每行的 CRLF。
func TestE文件追加文本(t *testing.T) {
	name := filepath.Join(t.TempDir(), "日志.txt")
	for _, text := range []string{"一", "二"} {
		if err := file.E文件追加文本(name, text); err != nil {
			t.Fatal(err)
		}
	}
	checkFile(t, name, "一\r\n二\r\n")
}

// TestE文件保存 验证相同内容保留修改时间，发生变化时写出。
func TestE文件保存(t *testing.T) {
	name := fixtureFile(t, "初稿")
	stamp := time.Unix(1600000000, 0)
	if err := os.Chtimes(name, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := file.E文件保存(name, "初稿"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil || !info.ModTime().Equal(stamp) {
		t.Fatalf("重复保存后状态 %v，错误 %v", info, err)
	}
	if err := file.E文件保存(name, "定稿"); err != nil {
		t.Fatal(err)
	}
	checkFile(t, name, "定稿")
}

// TestE取文件Mime 验证空文件、缺失文件及 GIF 文件头。
func TestE取文件Mime(t *testing.T) {
	if got := file.E取文件Mime(fixtureFile(t, "你好")); got != "text/plain; charset=utf-8" {
		t.Errorf("短文本类型 %q", got)
	}
	name := fixtureFile(t, "")
	for _, p := range []string{name, name + ".missing"} {
		if got := file.E取文件Mime(p); got != "" {
			t.Errorf("无数据时类型 %q", got)
		}
	}
	if got := file.E取文件Mime(fixtureFile(t, "GIF89a")); got != "image/gif" {
		t.Errorf("GIF 类型为 %q", got)
	}
}

// TestSafePaths 检查临时文件返回路径、错误处理及同一源文件的保护。
func TestSafePaths(t *testing.T) {
	dir := t.TempDir()
	f, path, err := file.E取临时文件名(dir)
	if err != nil {
		t.Fatal(err)
	}
	if path != f.Name() {
		t.Errorf("临时文件路径 %q 与 %q 不符", path, f.Name())
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if f, path, err := file.E取临时文件名(path); f != nil || path != "" || err == nil {
		t.Fatal("失败时应返回空文件、空路径和错误")
	}
	if err := file.E文件追加文本(filepath.Join(path, "不存在"), "内容"); err == nil {
		t.Fatal("父目录是文件应报告错误")
	}
	if err := file.E写到文件(path, []byte("原文")); err != nil {
		t.Fatal(err)
	}
	if file.E复制文件(path, path) == nil || file.E读入文本(path) != "原文" {
		t.Fatal("复制到自身不应截断文件")
	}
}
