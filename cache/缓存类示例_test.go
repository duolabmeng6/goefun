package cache_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/cache/memory"
)

// 包装内存后端，未命中时返回 nil。
func ExampleNew缓存类() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	fmt.Println(cache.Get("lang") == nil)
	// Output:
	// true
}

// 写入后按原键读取语言选项。
func ExampleE缓存类_Set() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.Get("lang"))
	// Output:
	// zh
}

// 写入后按原键读取语言选项。
func ExampleE缓存类_E设置值() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.E设置值("lang", "zh", 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.Get("lang"))
	// Output:
	// zh
}

// 删除后检查键是否还存在。
func ExampleE缓存类_Del() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		panic(err)
	}
	if err := cache.Del("lang"); err != nil {
		panic(err)
	}
	fmt.Println(cache.Get("lang") == nil)
	// Output:
	// true
}

// 删除后检查键是否还存在。
func ExampleE缓存类_E删除() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		panic(err)
	}
	if err := cache.E删除("lang"); err != nil {
		panic(err)
	}
	fmt.Println(cache.Get("lang") == nil)
	// Output:
	// true
}

// 读取存入内存的 Go 值。
func ExampleE缓存类_Get() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", 42, 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.Get("item"))
	// Output:
	// 42
}

// 取出先前保存的名称。
func ExampleE缓存类_E取值() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", "桃", 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.E取值("item"))
	// Output:
	// 桃
}

// 读取缓存的字符串。
func ExampleE缓存类_GetString() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", "茶", 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.GetString("item"))
	// Output:
	// 茶
}

// 把十进制文本转为整数。
func ExampleE缓存类_GetInt() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", "12", 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.GetInt("item"))
	// Output:
	// 12
}

// 读取缓存中的浮点数。
func ExampleE缓存类_GetFloat() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", 1.25, 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.GetFloat("item"))
	// Output:
	// 1.25
}

// 读取已开启的布尔选项。
func ExampleE缓存类_GetBool() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", true, 60); err != nil {
		panic(err)
	}
	fmt.Println(cache.GetBool("item"))
	// Output:
	// true
}

// 将缓存的 Base64 文本还原为字节。
func ExampleE缓存类_GetBytes() {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("item", "R28=", 60); err != nil {
		panic(err)
	}
	fmt.Println(string(cache.GetBytes("item")))
	// Output:
	// Go
}
