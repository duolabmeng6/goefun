package esqlite_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/model/esqlite"
	"gorm.io/gorm"
)

// 创建实例后再打开内存数据库。
func ExampleNewESqlite() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	fmt.Println("已打开")
	// Output:
	// 已打开
}

// 在临时目录创建数据库文件。
func ExampleESqlite_E打开数据库() {
	dir, err := os.MkdirTemp("", "sqlite-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "demo.db")
	db := esqlite.NewESqlite()
	if err := db.E打开数据库(file); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		panic(err)
	}
	_, err = os.Stat(file)
	fmt.Println(err == nil)
	// Output:
	// true
}

// 在临时内存库执行计算。
func ExampleESqlite_E打开内存数据库() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	rows, err := db.E执行查询SQL("SELECT 2+3 AS total")
	if err != nil {
		panic(err)
	}
	fmt.Println(rows[0]["total"])
	// Output:
	// 5
}

// 完成操作后检查关闭结果。
func ExampleESqlite_E关闭数据库() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	fmt.Println(db.E关闭数据库() == nil)
	// Output:
	// true
}

// 建表并写入一条固定记录。
func ExampleESqlite_E执行SQL() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		panic(err)
	}
	if err := db.E执行SQL("INSERT INTO items VALUES ('梨')"); err != nil {
		panic(err)
	}
	rows, err := db.E执行查询SQL("SELECT name FROM items")
	if err != nil {
		panic(err)
	}
	fmt.Println(rows[0]["name"])
	// Output:
	// 梨
}

// 即使查询数字，返回的列值也是文本。
func ExampleESqlite_E执行查询SQL() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	rows, err := db.E执行查询SQL("SELECT 3 AS qty")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T %v\n", rows[0]["qty"], rows[0]["qty"])
	// Output:
	// string 3
}

// 在事务中用参数绑定写入数据，再从数据库读回。
func ExampleESqlite_E执行事务() {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		panic(err)
	}
	defer db.E关闭数据库()
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		panic(err)
	}
	err := db.E执行事务(func(tx *gorm.DB) error {
		return tx.Exec("INSERT INTO items VALUES (?)", "苹果").Error
	})
	if err != nil {
		panic(err)
	}
	rows, err := db.E执行查询SQL("SELECT name FROM items")
	if err != nil {
		panic(err)
	}
	fmt.Println(rows[0]["name"])
	// Output:
	// 苹果
}
