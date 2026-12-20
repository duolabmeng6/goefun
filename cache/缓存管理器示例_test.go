package cache_test

import (
	"errors"
	"fmt"
	"os"

	"github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/cache/file"
	"github.com/duolabmeng6/goefun/v2/cache/memory"
)

// 给默认文件缓存起名，写入后按原键读回。
func ExampleNew缓存管理器() {
	dir, err := os.MkdirTemp("", "cache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", file.NewFile缓存器(dir)); err != nil {
		panic(err)
	}
	if err := m.E设置值("语言", "中文"); err != nil {
		panic(err)
	}
	value, err := m.E取值("语言")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 中文
}

// 给已选的名称注册后端，注册之前会报错。
func ExampleE缓存管理器_SetStorage() {
	m := cache.New缓存管理器("本地")
	_, err := m.Get("主题")
	fmt.Println(errors.Is(err, cache.ErrStorageNotFound))
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	ok, err := m.Exists("主题")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// true
	// false
}

// 临时选择备用后端，默认后端保持原值。
func ExampleE缓存管理器_GetStorage() {
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.SetStorage("备用", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.Set("颜色", "蓝"); err != nil {
		panic(err)
	}
	spare := m.GetStorage("备用")
	if err := spare.Set("颜色", "绿"); err != nil {
		panic(err)
	}
	v, err := m.Get("颜色")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	v, err = spare.Get("颜色")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)

	// Output:
	// 蓝
	// 绿
}

// 用不限时的值覆盖限时键。
func ExampleE缓存管理器_Set() {
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.Set("版本", "草稿", 60); err != nil {
		panic(err)
	}
	if err := m.Set("版本", "定稿"); err != nil {
		panic(err)
	}
	v, err := m.Get("版本")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)

	// Output:
	// 定稿
}

// 用错误区分未命中和已保存的空值。
func ExampleE缓存管理器_Get() {
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	_, err := m.Get("备注")
	fmt.Println(errors.Is(err, cache.ErrNotFound))
	if err := m.Set("备注", nil); err != nil {
		panic(err)
	}
	v, err := m.Get("备注")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)

	// Output:
	// true
	// <nil>
}

// 已保存的 nil 仍算命中。
func ExampleE缓存管理器_Exists() {
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.Set("备注", nil); err != nil {
		panic(err)
	}
	ok, err := m.Exists("备注")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// true
}

// 重复删除不报错。
func ExampleE缓存管理器_Delete() {
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.Set("主题", "深色"); err != nil {
		panic(err)
	}
	if err := m.Delete("主题"); err != nil {
		panic(err)
	}
	if err := m.Delete("主题"); err != nil {
		panic(err)
	}
	ok, err := m.Exists("主题")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// false
}

// 替换后端后可继续用原管理器读取新后端。
func ExampleE缓存管理器_E设置缓存器() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置值("城市", "杭州"); err != nil {
		panic(err)
	}
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	ok, err := m.E是否存在("城市")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// false
}

// 只在指定后端记录浏览次数。
func ExampleE缓存管理器_E取缓存器() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置缓存器("统计", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	统计 := m.E取缓存器("统计")
	if err := 统计.E设置值("次数", 3); err != nil {
		panic(err)
	}
	v, err := 统计.E取值("次数")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	ok, err := m.E是否存在("次数")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// 3
	// false
}

// 在一分钟内缓存查询结果。
func ExampleE缓存管理器_E设置值() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置值("库存", 12, 60); err != nil {
		panic(err)
	}
	v, err := m.E取值("库存")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)

	// Output:
	// 12
}

// 读取默认后端中的语言偏好。
func ExampleE缓存管理器_E取值() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置值("语言", "中文"); err != nil {
		panic(err)
	}
	v, err := m.E取值("语言")
	if err != nil {
		panic(err)
	}
	fmt.Println(v)

	// Output:
	// 中文
}

// 空字符串也算有效值。
func ExampleE缓存管理器_E是否存在() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置值("备注", ""); err != nil {
		panic(err)
	}
	ok, err := m.E是否存在("备注")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// true
}

// 删除旧值后检查缓存。
func ExampleE缓存管理器_E删除() {
	m := cache.New缓存管理器("本地")
	if err := m.E设置缓存器("本地", memory.NewMem缓存器()); err != nil {
		panic(err)
	}
	if err := m.E设置值("库存", 12); err != nil {
		panic(err)
	}
	if err := m.E删除("库存"); err != nil {
		panic(err)
	}
	ok, err := m.E是否存在("库存")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok)

	// Output:
	// false
}
