package zipfile_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/zipfile"
)

// 将一份笔记打包，并确认输出文件可读。
func ExampleZip压缩到文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(目录)
	原件 := filepath.Join(目录, "note.txt")
	检查示例错误(os.WriteFile(原件, []byte("中文笔记"), 0600))
	归档 := filepath.Join(目录, "example.zip")
	检查示例错误(zipfile.Zip压缩到文件(原件, 归档))
	包, err := zip.OpenReader(归档)
	检查示例错误(err)
	defer 包.Close()
	fmt.Println(包.File[0].Name)
	// Output:
	// note.txt
}

// 把笔记打包到内存并读取成员数。
func ExampleZip压缩到io() {
	目录, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(目录)
	原件 := filepath.Join(目录, "note.txt")
	检查示例错误(os.WriteFile(原件, []byte("中文笔记"), 0600))
	var 数据 bytes.Buffer
	检查示例错误(zipfile.Zip压缩到io(原件, &数据))
	包, err := zip.NewReader(bytes.NewReader(数据.Bytes()), int64(数据.Len()))
	检查示例错误(err)
	fmt.Println(len(包.File))
	// Output:
	// 1
}

// 解压到单独的目录并读回笔记。
func ExampleZip解压从文件() {
	目录, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(目录)
	原件 := filepath.Join(目录, "note.txt")
	检查示例错误(os.WriteFile(原件, []byte("中文笔记"), 0600))
	归档 := filepath.Join(目录, "example.zip")
	检查示例错误(zipfile.Zip压缩到文件(原件, 归档))
	目标 := filepath.Join(目录, "out")
	检查示例错误(zipfile.Zip解压从文件(归档, 目标))
	内容, err := os.ReadFile(filepath.Join(目标, "note.txt"))
	检查示例错误(err)
	fmt.Println(string(内容))
	// Output:
	// 中文笔记
}

// 解压到单独的目录并读回笔记。
func ExampleZip解压从数据() {
	目录, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(目录)
	原件 := filepath.Join(目录, "note.txt")
	检查示例错误(os.WriteFile(原件, []byte("中文笔记"), 0600))
	var 数据 bytes.Buffer
	检查示例错误(zipfile.Zip压缩到io(原件, &数据))
	目标 := filepath.Join(目录, "out")
	检查示例错误(zipfile.Zip解压从数据(数据.Bytes(), 目标))
	内容, err := os.ReadFile(filepath.Join(目标, "note.txt"))
	检查示例错误(err)
	fmt.Println(string(内容))
	// Output:
	// 中文笔记
}

// 检查示例错误 让示例在操作失败时报告原始错误并停止。
func 检查示例错误(err error) {
	if err != nil {
		panic(err)
	}
}
