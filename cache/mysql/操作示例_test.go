package mysql

import (
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"github.com/duolabmeng6/goefun/v3/internal/sqlcache"
)

// inMemoryMySQL 将缓存的 SQL 操作置于一次性 SQLite 库中，不建立 MySQL 连接。
// 此辅助函数只存在于包内测试，实际使用时由 NewMysql缓存器 提供实例。
func inMemoryMySQL() (*Mysql缓存器, func()) {
	store, err := sqlcache.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	backend := &Mysql缓存器{store: store}
	return backend, func() { backend.Close() }
}

// 在测试用的本地数据库上释放连接池。
func ExampleMysql缓存器_Close() {
	c, _ := inMemoryMySQL()
	fmt.Println(c.Close() == nil)
	// Output:
	// true
}

// 包内示例用 SQLite 模拟存储。写入有效期为 60 秒的值并回读。
func ExampleMysql缓存器_Set() {
	cache, closeDB := inMemoryMySQL()
	defer closeDB()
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

// 包内示例用 SQLite 模拟存储。检查错误后读取语言偏好。
func ExampleMysql缓存器_Get() {
	cache, closeDB := inMemoryMySQL()
	defer closeDB()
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

// 包内示例用 SQLite 模拟存储。删除后再次读取，确认键已不存在。
func ExampleMysql缓存器_Del() {
	cache, closeDB := inMemoryMySQL()
	defer closeDB()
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
