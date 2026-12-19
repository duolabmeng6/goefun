package oss

import (
	"fmt"
	"strings"
)

// 创建示例配置，确认对象前缀会补齐斜线。
func ExampleNew阿里云OSS储存器() {
	cfg := E配置{Bucket: "demo-bucket", PathPrefix: "docs", Endpoint: "https://example.invalid"}
	disk := New阿里云OSS储存器(cfg)
	fmt.Println(disk.配置.PathPrefix)
	// Output:
	// docs/
}

// 用本地对象服务演示上传和读取，不访问云端。
func ExampleE阿里云OSS储存器_Put() {
	disk, closeServer := newLocalOSS()
	defer closeServer()
	if err := disk.Put("note.txt", "本地示例"); err != nil {
		panic(err)
	}
	data, err := disk.Get("note.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// 本地示例
}

// 在包内本地服务上复制、移动、删除并核对剩余对象。
func ExampleE阿里云OSS储存器_Move() {
	disk, closeServer := newLocalOSS()
	defer closeServer()
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	if ok, err := disk.Copy("a.txt", "b.txt"); err != nil || !ok {
		panic("无法复制")
	}
	if ok, err := disk.Move("b.txt", "c.txt"); err != nil || !ok {
		panic("无法移动")
	}
	if err := disk.Delete("a.txt"); err != nil {
		panic(err)
	}
	keys, err := disk.List("")
	if err != nil {
		panic(err)
	}
	fmt.Println(keys)
	// Output:
	// [c.txt]
}

// 读取本地对象的大小和媒体类型。
func ExampleE阿里云OSS储存器_Size() {
	disk, closeServer := newLocalOSS()
	defer closeServer()
	if err := disk.Put("a.txt", "Go"); err != nil {
		panic(err)
	}
	found, err := disk.Exists("a.txt")
	if err != nil {
		panic(err)
	}
	size, err := disk.Size("a.txt")
	if err != nil {
		panic(err)
	}
	mime, err := disk.MimeType("a.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(found, size, strings.HasPrefix(mime, "text/plain"))
	// Output:
	// true 2 true
}
