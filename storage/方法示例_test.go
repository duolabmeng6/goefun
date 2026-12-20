package storage_test

import (
	"fmt"
	"os"
	"strings"

	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// 写入一段中文文本。
func ExampleE文件储存类_E保存文件() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	fmt.Println(disk.E保存文件("a.txt", "你好") == nil)
	// Output:
	// true
}

// 写入一段中文文本。
func ExampleE文件储存类_Put() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	fmt.Println(disk.Put("a.txt", "你好") == nil)
	// Output:
	// true
}

// 读取指定键下的文本内容。
func ExampleE文件储存类_E获取文件() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.E保存文件("a.txt", "你好"); err != nil {
		panic(err)
	}
	data, err := disk.E获取文件("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// 你好
}

// 读取指定键下的文本内容。
func ExampleE文件储存类_Get() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	data, err := disk.Get("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// 你好
}

// 删除已有文件。
func ExampleE文件储存类_Delete() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	fmt.Println(disk.Delete("a.txt") == nil)
	// Output:
	// true
}

// 把文件复制到另一个键，保留原件。
func ExampleE文件储存类_Copy() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	ok, err := disk.Copy("a.txt", "b.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)
	// Output:
	// true
}

// 把文件移动到新键。
func ExampleE文件储存类_E移动文件() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.E保存文件("a.txt", "你好"); err != nil {
		panic(err)
	}
	ok, err := disk.E移动文件("a.txt", "b.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)
	// Output:
	// true
}

// 把文件移动到新键。
func ExampleE文件储存类_Move() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	ok, err := disk.Move("a.txt", "b.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)
	// Output:
	// true
}

// 检查已保存文件是否存在。
func ExampleE文件储存类_E文件是否存在() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.E保存文件("a.txt", "你好"); err != nil {
		panic(err)
	}
	ok, err := disk.E文件是否存在("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)
	// Output:
	// true
}

// 检查已保存文件是否存在。
func ExampleE文件储存类_Exists() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	ok, err := disk.Exists("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)
	// Output:
	// true
}

// 核对两个 UTF-8 汉字占用的字节数。
func ExampleE文件储存类_Size() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	size, err := disk.Size("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(size)
	// Output:
	// 6
}

// 列举刚写入的文件名。
func ExampleE文件储存类_E获取文件列表() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.E保存文件("a.txt", "你好"); err != nil {
		panic(err)
	}
	keys, err := disk.E获取文件列表("")
	if err != nil {
		panic(err)
	}
	fmt.Println(keys)
	// Output:
	// [a.txt]
}

// 列举刚写入的文件名。
func ExampleE文件储存类_List() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	keys, err := disk.List("")
	if err != nil {
		panic(err)
	}
	fmt.Println(keys)
	// Output:
	// [a.txt]
}

// 确认短文本的媒体类型。
func ExampleE文件储存类_MimeType() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	mime, err := disk.MimeType("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.HasPrefix(mime, "text/plain"))
	// Output:
	// true
}

// 注册本地目录后访问空目录。
func ExampleE文件储存类_E设置储存器() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	keys, err := disk.List("")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(keys))
	// Output:
	// 0
}

// 先选中另一个名称，再为它注册后端。
func ExampleE文件储存类_E储存器() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("original")
	selected := disk.E储存器("draft")
	disk.E设置储存器("draft", local.New本地文件储存器(dir))
	fmt.Println(selected.E保存文件("draft.txt", "草稿") == nil)
	// Output:
	// true
}
