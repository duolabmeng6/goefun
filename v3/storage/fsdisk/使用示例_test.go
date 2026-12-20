package fsdisk_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/duolabmeng6/go-filesystem"
	"github.com/duolabmeng6/go-filesystem/local"
	"github.com/duolabmeng6/goefun/v3/storage"
	"github.com/duolabmeng6/goefun/v3/storage/fsdisk"
)

// demoDisk 为示例创建临时磁盘，返回清理函数。
func demoDisk() (*fsdisk.E文件系统储存器, func()) {
	root, err := os.MkdirTemp("", "goefun-fsdisk-")
	if err != nil {
		panic(err)
	}
	d, err := fsdisk.New本地磁盘(root)
	if err != nil {
		_ = os.RemoveAll(root)
		panic(err)
	}
	return d, func() { _ = os.RemoveAll(root) }
}

// 将现有的只读适配器注册到 GoEfun 中。
func ExampleNew() {
	root, err := os.MkdirTemp("", "read-only-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)
	a, err := local.New(local.Config{Root: root})
	if err != nil {
		panic(err)
	}
	d, err := fsdisk.New(filesystem.NewDisk(filesystem.ReadOnly(a)))
	if err != nil {
		panic(err)
	}
	reg := storage.New文件储存类("资料").E设置储存器("资料", d)
	err = reg.E保存文件("a.txt", "不可写")
	fmt.Println(errors.Is(err, filesystem.ErrReadOnly))
	// Output: true
}

// 用中文命令保存文件并读回内容。
func ExampleNew本地磁盘() {
	root, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)
	disk, err := fsdisk.New本地磁盘(root)
	if err != nil {
		panic(err)
	}
	文件 := storage.New文件储存类("资料").E设置储存器("资料", disk)
	if err := 文件.E保存文件("笔记/标题.txt", "海边日记"); err != nil {
		panic(err)
	}
	内容, err := 文件.E获取文件("笔记/标题.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(内容))
	// Output: 海边日记
}

// 从 go-filesystem 管理器选择已经配置好的默认磁盘。
func ExampleFromManager() {
	d, stop := demoDisk()
	defer stop()
	m := filesystem.New(filesystem.WithDefaultDisk("文档"))
	if err := m.RegisterDisk("文档", d.E取磁盘()); err != nil {
		panic(err)
	}
	selected, err := fsdisk.FromManager(m, "")
	if err != nil {
		panic(err)
	}
	fmt.Println(selected.E取磁盘().Name())
	// Output: 文档
}

// 在需要流式读取时直接调用原磁盘的 Open 方法。
func ExampleE文件系统储存器_E取磁盘() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("msg", "文本"); err != nil {
		panic(err)
	}
	r, err := d.E取磁盘().Open(context.Background(), "msg")
	if err != nil {
		panic(err)
	}
	defer r.Close()
	n, err := io.Copy(io.Discard, r)
	fmt.Println(n, err)
	// Output: 6 <nil>
}

// 取消本次请求，其他请求仍可使用原磁盘。
func ExampleE文件系统储存器_WithContext() {
	d, stop := demoDisk()
	defer stop()
	ctx, cancel := context.WithCancel(context.Background())
	view, err := d.WithContext(ctx)
	if err != nil {
		panic(err)
	}
	cancel()
	fmt.Println(errors.Is(view.Put("a", "甲"), context.Canceled))
	fmt.Println(d.Put("a", "乙"))
	// Output:
	// true
	// <nil>
}

// 从读取器当前位置写入文件。
func ExampleE文件系统储存器_Put() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("a.txt", strings.NewReader("hello")); err != nil {
		panic(err)
	}
	fmt.Println(d.Size("a.txt"))
	// Output: 5 <nil>
}

// 读取完整字节集，使用 errors.Is 识别文件不存在。
func ExampleE文件系统储存器_Get() {
	d, stop := demoDisk()
	defer stop()
	_, err := d.Get("missing")
	fmt.Println(errors.Is(err, filesystem.ErrNotFound))
	// Output: true
}

// 删除临时磁盘上的单个文件。
func ExampleE文件系统储存器_Delete() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("a", []byte{1}); err != nil {
		panic(err)
	}
	if err := d.Delete("a"); err != nil {
		panic(err)
	}
	fmt.Println(d.Exists("a"))
	// Output: false <nil>
}

// 移动成功后旧键不再指向原文件。
func ExampleE文件系统储存器_Move() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("old", "内容"); err != nil {
		panic(err)
	}
	ok, err := d.Move("old", "new")
	if err != nil {
		panic(err)
	}
	exists, err := d.Exists("old")
	fmt.Println(ok, exists, err)
	// Output: true false <nil>
}

// 复制文件后两份内容分别保留。
func ExampleE文件系统储存器_Copy() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("source", "内容"); err != nil {
		panic(err)
	}
	if _, err := d.Copy("source", "copy"); err != nil {
		panic(err)
	}
	fmt.Println(d.List(""))
	// Output: [copy source] <nil>
}

// 检查一个尚未写入的键。
func ExampleE文件系统储存器_Exists() {
	d, stop := demoDisk()
	defer stop()
	fmt.Println(d.Exists("new.txt"))
	// Output: false <nil>
}

// 大小以字节为单位。
func ExampleE文件系统储存器_Size() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("a.txt", "海风"); err != nil {
		panic(err)
	}
	fmt.Println(d.Size("a.txt"))
	// Output: 6 <nil>
}

// 列出当前目录的文件，返回键可直接读取。
func ExampleE文件系统储存器_List() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("notes/a", "一"); err != nil {
		panic(err)
	}
	if err := d.Put("notes/sub/b", "二"); err != nil {
		panic(err)
	}
	names, err := d.List("notes")
	if err != nil {
		panic(err)
	}
	for _, k := range names {
		b, err := d.Get(k)
		if err != nil {
			panic(err)
		}
		fmt.Println(k, string(b))
	}
	// Output: notes/a 一
}

// 根据内容识别无扩展名的文本。
func ExampleE文件系统储存器_MimeType() {
	d, stop := demoDisk()
	defer stop()
	if err := d.Put("item", "note"); err != nil {
		panic(err)
	}
	mime, err := d.MimeType("item")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.HasPrefix(mime, "text/plain"))
	// Output: true
}
