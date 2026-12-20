package fsdisk_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/quick"

	"github.com/duolabmeng6/go-filesystem"
	"github.com/duolabmeng6/go-filesystem/local"
	"github.com/duolabmeng6/goefun/v3/storage"
	"github.com/duolabmeng6/goefun/v3/storage/fsdisk"
	basic "github.com/duolabmeng6/goefun/v3/storage/local"
)

// newTestDisk 为本用例创建独立目录和真实的本地磁盘。
func newTestDisk(t *testing.T) *fsdisk.E文件系统储存器 {
	t.Helper()
	d, err := fsdisk.New本地磁盘(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestNew本地磁盘 通过 GoEfun 的中文注册表调用全部九项操作，核对读写与原后端互不干扰。
func TestNew本地磁盘(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "资料")
	d, err := fsdisk.New本地磁盘(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg := storage.New文件储存类("原有")
	reg.E设置储存器("原有", basic.New本地文件储存器(t.TempDir())).E设置储存器("扩展", d)
	if err = reg.E保存文件("笔记/一.txt", "原来"); err != nil {
		t.Fatal(err)
	}
	files := reg.E储存器("扩展")
	if err = files.E保存文件("笔记/一.txt", "你好"); err != nil {
		t.Fatal(err)
	}
	if b, err := reg.E获取文件("笔记/一.txt"); err != nil || string(b) != "原来" {
		t.Fatal(string(b), err)
	}
	if b, err := files.E获取文件("笔记/一.txt"); err != nil || string(b) != "你好" {
		t.Fatal(string(b), err)
	}
	if n, err := files.E获取文件大小("笔记/一.txt"); err != nil || n != 6 {
		t.Fatal(n, err)
	}
	if mime, err := files.E获取文件类型("笔记/一.txt"); err != nil || !strings.HasPrefix(mime, "text/plain") {
		t.Fatal(mime, err)
	}
	if ok, err := files.E复制文件("笔记/一.txt", "笔记/二.txt"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if ok, err := files.E移动文件("笔记/二.txt", "笔记/三.txt"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if ok, err := files.E文件是否存在("笔记/二.txt"); ok || err != nil {
		t.Fatal(ok, err)
	}
	if err = files.E保存文件("笔记/子目录/x", "不列出"); err != nil {
		t.Fatal(err)
	}
	list, err := files.E获取文件列表("笔记")
	if err != nil || !reflect.DeepEqual(list, []string{"笔记/一.txt", "笔记/三.txt"}) {
		t.Fatal(list, err)
	}
	for _, k := range list {
		if b, err := files.E获取文件(k); err != nil || string(b) != "你好" {
			t.Fatal(k, string(b), err)
		}
	}
	if err = files.E删除文件("笔记/三.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(dir, "笔记", "三.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err = fsdisk.New本地磁盘(""); !errors.Is(err, filesystem.ErrInvalidPath) {
		t.Fatal(err)
	}
	if _, err = fsdisk.New本地磁盘(filepath.Join(dir, "笔记", "一.txt")); err == nil {
		t.Fatal("把文件当作目录")
	}
}

// TestNew 核对空磁盘、类型化空指针和底层标识。
func TestNew(t *testing.T) {
	var null *local.Adapter
	for _, disk := range []*filesystem.Disk{nil, {}, filesystem.NewDisk(nil), filesystem.NewDisk(null)} {
		if _, err := fsdisk.New(disk); !errors.Is(err, filesystem.ErrDiskNotFound) {
			t.Fatal(err)
		}
	}
	var empty *fsdisk.E文件系统储存器
	if empty.E取磁盘() != nil {
		t.Fatal("空磁盘应无后端")
	}
	if _, err := empty.WithContext(context.Background()); !errors.Is(err, filesystem.ErrDiskNotFound) {
		t.Fatal(err)
	}
	var zero fsdisk.E文件系统储存器
	if _, err := zero.Get("a"); !errors.Is(err, filesystem.ErrDiskNotFound) {
		t.Fatal(err)
	}
	raw, err := local.NewDisk(local.Config{Root: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	d, err := fsdisk.New(raw)
	if err != nil || d.E取磁盘() != raw {
		t.Fatal(err)
	}
	if err = raw.Put(context.Background(), "raw", []byte("test")); err != nil {
		t.Fatal(err)
	}
	if b, err := d.Get("raw"); err != nil || string(b) != "test" {
		t.Fatal(b, err)
	}
}

// TestFromManager 绑定默认盘与命名盘，验证作用域、只读保护和替换后快照。
func TestFromManager(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	m, err := filesystem.NewFromConfig(ctx, filesystem.Config{
		Default: "编辑", Disks: map[string]filesystem.DiskConfig{
			"编辑": {Driver: "local", Root: root, PathPrefix: "资料"},
			"浏览": {Driver: "local", Root: root, PathPrefix: "资料", ReadOnly: true},
		}}, filesystem.WithDriver("local", local.NewFactory()))
	if err != nil {
		t.Fatal(err)
	}
	editor, err := fsdisk.FromManager(m, "")
	if err != nil {
		t.Fatal(err)
	}
	reader, err := fsdisk.FromManager(m, "浏览")
	if err != nil {
		t.Fatal(err)
	}
	if err = editor.Put("原文", "甲"); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(root, "资料", "原文")); err != nil || string(b) != "甲" {
		t.Fatal(b, err)
	}
	if b, err := reader.Get("原文"); err != nil || string(b) != "甲" {
		t.Fatal(b, err)
	}
	if list, err := reader.List(""); err != nil || !reflect.DeepEqual(list, []string{"原文"}) {
		t.Fatal(list, err)
	}
	if err = reader.Put("原文", "乙"); !errors.Is(err, filesystem.ErrReadOnly) {
		t.Fatal(err)
	}
	if err = reader.Delete("原文"); !errors.Is(err, filesystem.ErrReadOnly) {
		t.Fatal(err)
	}
	if ok, err := reader.Copy("原文", "副本"); ok || !errors.Is(err, filesystem.ErrReadOnly) {
		t.Fatal(ok, err)
	}
	if ok, err := reader.Move("原文", "副本"); ok || !errors.Is(err, filesystem.ErrReadOnly) {
		t.Fatal(ok, err)
	}
	if err = m.ReplaceDisk("编辑", newTestDisk(t).E取磁盘()); err != nil {
		t.Fatal(err)
	}
	replacement, err := fsdisk.FromManager(m, "编辑")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := replacement.Exists("原文"); err != nil || ok {
		t.Fatal(ok, err)
	}
	if b, err := editor.Get("原文"); err != nil || string(b) != "甲" {
		t.Fatal(b, err)
	}
	if _, err = fsdisk.FromManager(nil, ""); !errors.Is(err, filesystem.ErrDiskNotFound) {
		t.Fatal(err)
	}
	if _, err = fsdisk.FromManager(m, "未注册"); !errors.Is(err, filesystem.ErrDiskNotFound) {
		t.Fatal(err)
	}
}

// TestPut 对照现有本地后端，检查常见类型转换、空内容、流式读取和中途失败。
func TestPut(t *testing.T) {
	d := newTestDisk(t)
	other := basic.New本地文件储存器(t.TempDir())
	buf := bytes.NewBufferString("未消耗")
	for _, v := range []any{"汉字", []byte{0, 127, 255}, []byte(nil), nil, "", buf, []int{1, 10, 254}, 12345, true} {
		if err := d.Put("file", v); err != nil {
			t.Fatal(err)
		}
		if err := other.Put("file", v); err != nil {
			t.Fatal(err)
		}
		a, err := d.Get("file")
		b, e := other.Get("file")
		if err != nil || e != nil || !bytes.Equal(a, b) {
			t.Fatalf("%T %v %v %v %v", v, a, b, err, e)
		}
	}
	if buf.String() != "未消耗" {
		t.Fatal("字节缓冲区已被消耗")
	}
	if err := d.Put("file", strings.NewReader("流式")); err != nil {
		t.Fatal(err)
	}
	r, w := io.Pipe()
	sentinel := errors.New("读取失败")
	_ = w.CloseWithError(sentinel)
	defer r.Close()
	if err := d.Put("file", r); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if b, err := d.Get("file"); err != nil || string(b) != "流式" {
		t.Fatal(b, err)
	}
	for _, invalid := range []any{(*bytes.Buffer)(nil), (*strings.Reader)(nil)} {
		if err := d.Put("file", invalid); err == nil {
			t.Fatal("未拒绝空指针")
		}
	}
}

// TestWithContext 检查取消仅影响当前副本，所有接口在取消后都返回原始错误。
func TestWithContext(t *testing.T) {
	d := newTestDisk(t)
	var 空上下文 *struct{ context.Context }
	if _, err := d.WithContext(空上下文); err == nil {
		t.Fatal("空上下文")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	op, err := d.WithContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = op.Put("original", "保留"); err != nil {
		t.Fatal(err)
	}
	cancel()
	r := strings.NewReader("不读取")
	check := func(err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}
	check(op.Put("original", r))
	if r.Len() == 0 {
		t.Fatal("取消后消耗了输入")
	}
	_, err = op.Get("original")
	check(err)
	check(op.Delete("original"))
	_, err = op.Move("original", "new")
	check(err)
	_, err = op.Copy("original", "new")
	check(err)
	_, err = op.Exists("original")
	check(err)
	_, err = op.Size("original")
	check(err)
	_, err = op.List("")
	check(err)
	_, err = op.MimeType("original")
	check(err)
	if b, err := d.Get("original"); err != nil || string(b) != "保留" {
		t.Fatal(b, err)
	}
}

// TestPaths 核对非法路径、目录操作和同键转移不会更改已有文件。
func TestPaths(t *testing.T) {
	d := newTestDisk(t)
	if err := d.Put("sub/a", "original"); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../a", "a/../b", "/a", "C:/a", "a//b", "./a", "a\\b", "a\x00b", "NUL", ""} {
		if err := d.Put(key, "bad"); !errors.Is(err, filesystem.ErrInvalidPath) {
			t.Error(key, err)
		}
		if ok, err := d.Move("sub/a", key); ok || !errors.Is(err, filesystem.ErrInvalidPath) {
			t.Error(key, err)
		}
	}
	for _, transfer := range []func(string, string) (bool, error){d.Copy, d.Move} {
		if ok, err := transfer("sub/a", "sub/a"); ok || !errors.Is(err, filesystem.ErrInvalidPath) {
			t.Fatal(ok, err)
		}
		if ok, err := transfer("sub", "other"); ok || !errors.Is(err, filesystem.ErrInvalidPath) {
			t.Fatal(ok, err)
		}
		if ok, err := transfer("gone", "sub/a"); ok || !errors.Is(err, filesystem.ErrNotFound) {
			t.Fatal(ok, err)
		}
	}
	if b, err := d.Get("sub/a"); err != nil || string(b) != "original" {
		t.Fatal(b, err)
	}
	if n, err := d.Size("gone"); n != -1 || !errors.Is(err, filesystem.ErrNotFound) {
		t.Fatal(n, err)
	}
	if _, err := d.Get("gone"); !errors.Is(err, filesystem.ErrNotFound) {
		t.Fatal(err)
	}
	if err := d.Delete("sub"); err == nil {
		t.Fatal("意外删除整个目录")
	}
}

// TestConcurrent 在共享注册表上并发写入不同的键，检查选择器不串盘。
func TestConcurrent(t *testing.T) {
	reg := storage.New文件储存类("甲").E设置储存器("甲", newTestDisk(t)).E设置储存器("乙", newTestDisk(t))
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			name := []string{"甲", "乙"}[n%2]
			key := fmt.Sprintf("d/%d", n/2)
			op := reg.E储存器(name)
			if err := op.E保存文件(key, name); err != nil {
				t.Error(err)
				return
			}
			if b, err := op.E获取文件(key); err != nil || string(b) != name {
				t.Error(b, err)
			}
		}(i)
	}
	wg.Wait()
}

// TestFileRoundTrip 任意二进制数据经过中文保存、复制、移动和删除后保持字节数与内容一致。
func TestFileRoundTrip(t *testing.T) {
	c := storage.New文件储存类("测试").E设置储存器("测试", newTestDisk(t))
	property := func(data []byte) bool {
		if c.E保存文件("a", data) != nil {
			return false
		}
		if ok, err := c.E复制文件("a", "b"); !ok || err != nil {
			return false
		}
		if ok, err := c.E移动文件("b", "c"); !ok || err != nil {
			return false
		}
		if n, err := c.E获取文件大小("c"); err != nil || n != int64(len(data)) {
			return false
		}
		if b, err := c.E获取文件("c"); err != nil || !bytes.Equal(data, b) {
			return false
		}
		if ok, err := c.E文件是否存在("b"); ok || err != nil {
			return false
		}
		return c.E删除文件("c") == nil
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 64}); err != nil {
		t.Fatal(err)
	}
}
