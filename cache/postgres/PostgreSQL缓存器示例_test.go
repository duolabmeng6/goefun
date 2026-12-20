package postgres_test

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"github.com/duolabmeng6/goefun/v3/cache/postgres"
)

// 用内存 SQLite 演示两种数据库共用的 SQL，实际应用传入 PostgreSQL 连接池。
func ExampleE打开PostgreSQL缓存器() {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	c, err := postgres.E打开PostgreSQL缓存器(db, "商品")
	if err != nil {
		panic(err)
	}
	if err = c.Set("茶", "有货", 60); err != nil {
		panic(err)
	}
	value, err := c.Get("茶")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 有货
}

// localCache 为示例创建临时内存表。数据库由创建连接池的一方关闭。
func localCache() (*postgres.PostgreSQL缓存器, func()) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(1)
	c, err := postgres.E打开PostgreSQL缓存器(db, "")
	if err != nil {
		db.Close()
		panic(err)
	}
	return c, func() { db.Close() }
}

// 在临时内存表里覆盖同名键。
func ExamplePostgreSQL缓存器_Set() {
	c, closeDB := localCache()
	defer closeDB()
	if err := c.Set("城市", "杭州", 60); err != nil {
		panic(err)
	}
	if err := c.Set("城市", "成都", 120); err != nil {
		panic(err)
	}
	value, err := c.Get("城市")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 成都
}

// 从临时内存表读回布尔值。
func ExamplePostgreSQL缓存器_Get() {
	c, closeDB := localCache()
	defer closeDB()
	if err := c.Set("已确认", true, 60); err != nil {
		panic(err)
	}
	value, err := c.Get("已确认")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// true
}

// 从临时内存表删除一条记录，确认另一条记录仍能读取。
func ExamplePostgreSQL缓存器_Del() {
	c, closeDB := localCache()
	defer closeDB()
	for _, key := range []string{"甲", "乙"} {
		if err := c.Set(key, key, 60); err != nil {
			panic(err)
		}
	}
	if err := c.Del("甲"); err != nil {
		panic(err)
	}
	_, err := c.Get("甲")
	fmt.Println(err != nil)
	value, err := c.Get("乙")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// true
	// 乙
}
