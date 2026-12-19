package ecache_test

import (
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v2/ecache"
)

// 使用独立内存缓存。从新缓存读取不存在的键。
func ExampleNewMem缓存器() {
	cache := ecache.NewMem缓存器()
	_, err := cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用独立内存缓存。写入有效期为 60 秒的值并回读。
func ExampleMem缓存器_Set() {
	cache := ecache.NewMem缓存器()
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

// 使用独立内存缓存。检查错误后读取语言偏好。
func ExampleMem缓存器_Get() {
	cache := ecache.NewMem缓存器()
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

// 使用独立内存缓存。删除后再次读取，确认键已不存在。
func ExampleMem缓存器_Del() {
	cache := ecache.NewMem缓存器()
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	if err := cache.Del("name"); err != nil {
		panic(err)
	}
	_, err := cache.Get("name")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用独立临时目录。从新缓存读取不存在的键。
func ExampleNewFile缓存器() {
	dir, err := os.MkdirTemp("", "ecache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cache := ecache.NewFile缓存器(dir + string(os.PathSeparator))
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
	cache := ecache.NewFile缓存器(dir + string(os.PathSeparator))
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
	cache := ecache.NewFile缓存器(dir + string(os.PathSeparator))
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
	cache := ecache.NewFile缓存器(dir + string(os.PathSeparator))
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

// 使用内存中的 SQLite 库。从新缓存读取不存在的键。
func ExampleNewSqlite缓存器() {
	cache := ecache.NewSqlite缓存器(":memory:")
	_, err := cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用内存中的 SQLite 库。写入有效期为 60 秒的值并回读。
func ExampleSqlite缓存器_Set() {
	cache := ecache.NewSqlite缓存器(":memory:")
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

// 使用内存中的 SQLite 库。检查错误后读取语言偏好。
func ExampleSqlite缓存器_Get() {
	cache := ecache.NewSqlite缓存器(":memory:")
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

// 使用内存中的 SQLite 库。删除后再次读取，确认键已不存在。
func ExampleSqlite缓存器_Del() {
	cache := ecache.NewSqlite缓存器(":memory:")
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	if err := cache.Del("name"); err != nil {
		panic(err)
	}
	_, err := cache.Get("name")
	fmt.Println(err != nil)
	// Output:
	// true
}
