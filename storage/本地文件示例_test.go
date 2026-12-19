package storage_test

import (
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v3/storage"
)

// 保存并读回一个文件。
func ExampleNew本地文件储存器() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New本地文件储存器(dir)
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	value, err := disk.Get("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(value))
	// Output:
	// Go
}

// 获取文件字节数和直接子文件名。
func ExampleNew本地文件储存器_size() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New本地文件储存器(dir)
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	size, err := disk.Size("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(size)
	value, err := disk.List("")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 2
	// [a.txt]
}

// 保留原文件的同时移动副本。
func ExampleNew本地文件储存器_copy() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New本地文件储存器(dir)
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	ok, err := disk.Copy("a.txt", "b.txt")
	if err != nil || !ok {
		panic("复制失败")
	}
	ok, err = disk.Move("b.txt", "c.txt")
	if err != nil || !ok {
		panic("移动失败")
	}
	value, err := disk.Get("c.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(value))
	// Output:
	// Go
}

// 删除前后核对文件是否存在。
func ExampleNew本地文件储存器_delete() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New本地文件储存器(dir)
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	value, err := disk.Exists("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	if err := disk.Delete("a.txt"); err != nil {
		panic(err)
	}
	value, err = disk.Exists("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// true
	// false
}

// 读取文件头推测图片类型。
func ExampleNew本地文件储存器_mime() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := storage.New本地文件储存器(dir)
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	if err := disk.Put("icon.png", png); err != nil {
		panic(err)
	}
	value, err := disk.MimeType("icon.png")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// image/png
}
