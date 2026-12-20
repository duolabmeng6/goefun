package file_test

import (
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v3/cache/file"
)

// 使用独立临时目录。从新缓存读取不存在的键。
func ExampleNewFile缓存器() {
	dir, err := os.MkdirTemp("", "ecache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cache := file.NewFile缓存器(dir)
	_, err = cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用独立临时目录。写入有效期为 60 秒的值并回读。
func ExampleFile缓存器_Set() {
	dir, err := os.MkdirTemp("", "ecache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cache := file.NewFile缓存器(dir)
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	value, err := cache.Get("name")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 梨
}

// 使用独立临时目录。检查错误后读取语言偏好。
func ExampleFile缓存器_Get() {
	dir, err := os.MkdirTemp("", "ecache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cache := file.NewFile缓存器(dir)
	if err := cache.Set("lang", "zh", 60); err != nil {
		panic(err)
	}
	value, err := cache.Get("lang")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// zh
}

// 使用独立临时目录。删除后再次读取，确认键已不存在。
func ExampleFile缓存器_Del() {
	dir, err := os.MkdirTemp("", "ecache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cache := file.NewFile缓存器(dir)
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	if err := cache.Del("name"); err != nil {
		panic(err)
	}
	_, err = cache.Get("name")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 判断文件未找到是否表示未命中。
func ExampleFile缓存器_IsMiss() {
	dir, err := os.MkdirTemp("", "cache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	c := file.NewFile缓存器(dir)
	_, err = c.Get("城市")
	fmt.Println(c.IsMiss(err))
	// Output:
	// true
}
