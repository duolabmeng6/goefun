package local_test

import (
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v2/storage/local"
)

// 写入一段中文文本。
func ExampleE本地文件储存器_Put() {
	dir, err := os.MkdirTemp("", "storage-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	fmt.Println(disk.Put("a.txt", "你好") == nil)
	// Output:
	// true
}

// 读取指定键下的文本内容。
func ExampleE本地文件储存器_Get() {
	dir, err := os.MkdirTemp("", "storage-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查示例错误(disk.Put("a.txt", "你好"))
	data, err := disk.Get("a.txt")
	检查示例错误(err)
	fmt.Println(string(data))
	// Output:
	// 你好
}

// 把文件移动到新键。
func ExampleE本地文件储存器_Move() {
	dir, err := os.MkdirTemp("", "storage-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查示例错误(disk.Put("a.txt", "你好"))
	ok, err := disk.Move("a.txt", "b.txt")
	检查示例错误(err)
	fmt.Println(ok)
	// Output:
	// true
}

// 检查已保存文件是否存在。
func ExampleE本地文件储存器_Exists() {
	dir, err := os.MkdirTemp("", "storage-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查示例错误(disk.Put("a.txt", "你好"))
	ok, err := disk.Exists("a.txt")
	检查示例错误(err)
	fmt.Println(ok)
	// Output:
	// true
}

// 列举刚写入的文件名。
func ExampleE本地文件储存器_List() {
	dir, err := os.MkdirTemp("", "storage-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	disk := local.New本地文件储存器(dir)
	检查示例错误(disk.Put("a.txt", "你好"))
	keys, err := disk.List("")
	检查示例错误(err)
	fmt.Println(keys)
	// Output:
	// [a.txt]
}

// 检查示例错误 让示例在操作失败时报告原始错误并停止。
func 检查示例错误(err error) {
	if err != nil {
		panic(err)
	}
}
