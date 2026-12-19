package qiniu

import (
	"fmt"
	"strings"
)

// 使用本机对象服务，读取指定键下的文本内容。
func ExampleE七牛KODO储存器_Get() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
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

// 使用本机对象服务，删除已有文件。
func ExampleE七牛KODO储存器_Delete() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
	if err := disk.Put("a.txt", "你好"); err != nil {
		panic(err)
	}
	fmt.Println(disk.Delete("a.txt") == nil)
	// Output:
	// true
}

// 使用本机对象服务，把文件复制到另一个键，保留原件。
func ExampleE七牛KODO储存器_Copy() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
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

// 使用本机对象服务，检查已保存文件是否存在。
func ExampleE七牛KODO储存器_Exists() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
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

// 使用本机对象服务，列举刚写入的文件名。
func ExampleE七牛KODO储存器_List() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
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

// 使用本机对象服务，确认短文本的媒体类型。
func ExampleE七牛KODO储存器_MimeType() {
	disk, closeServer := newLocalKODO()
	defer closeServer()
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
