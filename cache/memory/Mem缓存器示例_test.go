package memory_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/cache/memory"
)

// 使用独立内存缓存。从新缓存读取不存在的键。
func ExampleNewMem缓存器() {
	cache := memory.NewMem缓存器()
	_, err := cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用独立内存缓存。写入有效期为 60 秒的值并回读。
func ExampleMem缓存器_Set() {
	cache := memory.NewMem缓存器()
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
	cache := memory.NewMem缓存器()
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
	cache := memory.NewMem缓存器()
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
