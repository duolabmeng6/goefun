package storage

import (
	"fmt"
	"strings"
)

// 仅在包内创建配置，确认对象前缀会补齐斜线。
func ExampleNew七牛KODO储存器() {
	cfg := 七牛KODO储存器配置{Bucket: "demo-bucket", PathPrefix: "docs"}
	disk := New七牛KODO储存器(cfg)
	fmt.Println(disk.七牛KODO储存器配置.PathPrefix)
	// Output:
	// docs/
}

// 用本地对象服务演示上传和读取，不访问云端。
func ExampleNew七牛KODO储存器_upload() {
	disk, closeServer := newLocalKODO()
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
func ExampleNew七牛KODO储存器_manage() {
	disk, closeServer := newLocalKODO()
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
func ExampleNew七牛KODO储存器_metadata() {
	disk, closeServer := newLocalKODO()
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

// 仅在包内创建配置，确认对象前缀会补齐斜线。
func ExampleNew阿里云OSS储存器() {
	cfg := 阿里云OSS储存器配置{Bucket: "demo-bucket", PathPrefix: "docs", Endpoint: "https://example.invalid"}
	disk := New阿里云OSS储存器(cfg)
	fmt.Println(disk.阿里云OSS储存器配置.PathPrefix)
	// Output:
	// docs/
}

// 用本地对象服务演示上传和读取，不访问云端。
func ExampleNew阿里云OSS储存器_upload() {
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
func ExampleNew阿里云OSS储存器_manage() {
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
func ExampleNew阿里云OSS储存器_metadata() {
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
