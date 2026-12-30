package storage_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// 用公开注册方法配置本地后端。保存并读回一个文件。
func ExampleNew文件储存类() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	检查后端错误(disk.E保存文件("a.txt", "Go"))
	value, err := disk.E获取文件("a.txt")
	检查后端错误(err)
	fmt.Println(string(value))
	// Output:
	// Go
}

// 用公开注册方法配置本地后端。获取文件字节数和直接子文件名。
func ExampleE文件储存类_E获取文件大小() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	检查后端错误(disk.E保存文件("a.txt", "Go"))
	size, err := disk.E获取文件大小("a.txt")
	检查后端错误(err)
	fmt.Println(size)
	value, err := disk.E获取文件列表("")
	检查后端错误(err)
	fmt.Println(value)
	// Output:
	// 2
	// [a.txt]
}

// 用公开注册方法配置本地后端。保留原文件的同时移动副本。
func ExampleE文件储存类_E复制文件() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	检查后端错误(disk.E保存文件("a.txt", "Go"))
	ok, err := disk.E复制文件("a.txt", "b.txt")
	if err != nil || !ok {
		panic("复制失败")
	}
	ok, err = disk.E移动文件("b.txt", "c.txt")
	if err != nil || !ok {
		panic("移动失败")
	}
	value, err := disk.E获取文件("c.txt")
	检查后端错误(err)
	fmt.Println(string(value))
	// Output:
	// Go
}

// 用公开注册方法配置本地后端。删除前后核对文件是否存在。
func ExampleE文件储存类_E删除文件() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	检查后端错误(disk.E保存文件("a.txt", "Go"))
	value, err := disk.E文件是否存在("a.txt")
	检查后端错误(err)
	fmt.Println(value)
	检查后端错误(disk.E删除文件("a.txt"))
	value, err = disk.E文件是否存在("a.txt")
	检查后端错误(err)
	fmt.Println(value)
	// Output:
	// true
	// false
}

// 用公开注册方法配置本地后端。读取文件头推测图片类型。
func ExampleE文件储存类_E获取文件类型() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	检查后端错误(disk.E保存文件("icon.png", png))
	value, err := disk.E获取文件类型("icon.png")
	检查后端错误(err)
	fmt.Println(value)
	// Output:
	// image/png
}

// 注册两个目录后，切换后端不会改变原有选择。
func ExampleE文件储存类_Disk() {
	dir, err := os.MkdirTemp("", "storage-")
	检查后端错误(err)
	defer os.RemoveAll(dir)
	disk := storage.New文件储存类("local").E设置储存器("local", local.New本地文件储存器(dir))
	disk.E设置储存器("backup", local.New本地文件储存器(filepath.Join(dir, "backup")))
	检查后端错误(disk.Put("a.txt", "Go"))
	local, err := disk.Disk("local").Exists("a.txt")
	检查后端错误(err)
	backup, err := disk.E储存器("backup").Exists("a.txt")
	检查后端错误(err)
	fmt.Println(local, backup)
	// Output:
	// true false
}

// 检查后端错误 让示例在操作失败时报告原始错误并停止。
func 检查后端错误(err error) {
	if err != nil {
		panic(err)
	}
}
