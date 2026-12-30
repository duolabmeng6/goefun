package local_test

import (
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// 保存并读回一个文件。
func ExampleNew本地文件储存器() {
	dir, err := os.MkdirTemp("", "storage-")
	检查文件错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查文件错误(disk.Put("a.txt", "Go"))
	value, err := disk.Get("a.txt")
	检查文件错误(err)
	fmt.Println(string(value))
	// Output:
	// Go
}

// 获取文件字节数和直接子文件名。
func ExampleE本地文件储存器_Size() {
	dir, err := os.MkdirTemp("", "storage-")
	检查文件错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查文件错误(disk.Put("a.txt", "Go"))
	size, err := disk.Size("a.txt")
	检查文件错误(err)
	fmt.Println(size)
	value, err := disk.List("")
	检查文件错误(err)
	fmt.Println(value)
	// Output:
	// 2
	// [a.txt]
}

// 保留原文件的同时移动副本。
func ExampleE本地文件储存器_Copy() {
	dir, err := os.MkdirTemp("", "storage-")
	检查文件错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查文件错误(disk.Put("a.txt", "Go"))
	ok, err := disk.Copy("a.txt", "b.txt")
	if err != nil || !ok {
		panic("复制失败")
	}
	ok, err = disk.Move("b.txt", "c.txt")
	if err != nil || !ok {
		panic("移动失败")
	}
	value, err := disk.Get("c.txt")
	检查文件错误(err)
	fmt.Println(string(value))
	// Output:
	// Go
}

// 删除前后核对文件是否存在。
func ExampleE本地文件储存器_Delete() {
	dir, err := os.MkdirTemp("", "storage-")
	检查文件错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查文件错误(disk.Put("a.txt", "Go"))
	value, err := disk.Exists("a.txt")
	检查文件错误(err)
	fmt.Println(value)
	检查文件错误(disk.Delete("a.txt"))
	value, err = disk.Exists("a.txt")
	检查文件错误(err)
	fmt.Println(value)
	// Output:
	// true
	// false
}

// 读取文件头推测图片类型。
func ExampleE本地文件储存器_MimeType() {
	dir, err := os.MkdirTemp("", "storage-")
	检查文件错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	检查文件错误(disk.Put("icon.png", png))
	value, err := disk.MimeType("icon.png")
	检查文件错误(err)
	fmt.Println(value)
	// Output:
	// image/png
}

// 检查文件错误 让示例在操作失败时报告原始错误并停止。
func 检查文件错误(err error) {
	if err != nil {
		panic(err)
	}
}
