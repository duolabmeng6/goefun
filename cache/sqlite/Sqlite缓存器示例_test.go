package sqlite_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/cache/sqlite"
)

// 使用内存中的 SQLite 库。从新缓存读取不存在的键。
func ExampleNewSqlite缓存器() {
	cache := sqlite.NewSqlite缓存器(":memory:")
	defer cache.Close()
	_, err := cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用内存中的 SQLite 库。写入有效期为 60 秒的值并回读。
func ExampleSqlite缓存器_Set() {
	cache := sqlite.NewSqlite缓存器(":memory:")
	defer cache.Close()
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
	cache := sqlite.NewSqlite缓存器(":memory:")
	defer cache.Close()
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
	cache := sqlite.NewSqlite缓存器(":memory:")
	defer cache.Close()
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

// 打开一个用完即关闭的内存数据库。
func ExampleE打开Sqlite缓存器() {
	c, err := sqlite.E打开Sqlite缓存器(":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c.Set("name", "茶", 60) == nil)
	// Output:
	// true
}

// 主动释放数据库资源。
func ExampleSqlite缓存器_Close() {
	c := sqlite.NewSqlite缓存器(":memory:")
	fmt.Println(c.Close() == nil)
	// Output:
	// true
}
