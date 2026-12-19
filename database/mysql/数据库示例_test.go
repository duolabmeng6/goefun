package mysql

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

// exampleDB 创建单连接内存库，只供包内示例和测试使用。
// 模拟商品表与元数据视图。正式调用先通过 Connect 或 E连接数据库 连接 MySQL。
func exampleDB() *Mysql数据库操作类 {
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(1)
	for _, statement := range []string{
		"CREATE TABLE items (name TEXT UNIQUE NOT NULL, qty INT DEFAULT 1)",
		"INSERT INTO items (name,qty) VALUES ('茶',2)",
		"ATTACH DATABASE ':memory:' AS information_schema",
		"CREATE TABLE information_schema.TABLES (TABLE_SCHEMA TEXT,TABLE_NAME TEXT)",
		"INSERT INTO information_schema.TABLES VALUES ('demo','items')",
		"CREATE TABLE information_schema.COLUMNS (TABLE_SCHEMA TEXT,TABLE_NAME TEXT,COLUMN_NAME TEXT,DATA_TYPE TEXT,COLUMN_COMMENT TEXT)",
		"INSERT INTO information_schema.COLUMNS VALUES ('demo','items','name','text','商品名')",
	} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			panic(err)
		}
	}
	return &Mysql数据库操作类{db: db, dbName: "demo"}
}

// 在包内示例的内存库中关闭连接池。
func ExampleMysql数据库操作类_E关闭数据库() {
	db := exampleDB()
	db.E关闭数据库()
	fmt.Println(db.db.Ping() != nil)
	// Output:
	// true
}

// 在包内示例的内存库中按数量查找商品名。
func ExampleMysql数据库操作类_Query() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.Query("SELECT name FROM items WHERE qty = :qty", H{"qty": 2})
	if err != nil {
		panic(err)
	}
	fmt.Println(v[0]["name"])
	// Output:
	// 茶
}

// 在包内示例的内存库中按数量查找商品名。
func ExampleMysql数据库操作类_E查询() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.E查询("SELECT name FROM items WHERE qty = :qty", H{"qty": 2})
	if err != nil {
		panic(err)
	}
	fmt.Println(v[0]["name"])
	// Output:
	// 茶
}

// 在包内示例的内存库中按数量查找商品名。
func ExampleMysql数据库操作类_QueryRaw() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.QueryRaw("SELECT name FROM items WHERE qty = ?", []interface{}{2})
	if err != nil {
		panic(err)
	}
	fmt.Println(v[0]["name"])
	// Output:
	// 茶
}

// 在包内示例的内存库中按名称插入商品，读取新记录 ID。
func ExampleMysql数据库操作类_Insert() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.Insert("INSERT INTO items(name) VALUES (:name)", H{"name": "梨"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 2
}

// 在包内示例的内存库中按名称插入商品，读取新记录 ID。
func ExampleMysql数据库操作类_E插入() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.E插入("INSERT INTO items(name) VALUES (:name)", H{"name": "梨"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 2
}

// 在包内示例的内存库中按名称更新数量并查看影响行数。
func ExampleMysql数据库操作类_Update() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.Update("UPDATE items SET qty = :qty WHERE name = :name", H{"qty": 5, "name": "茶"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中按名称更新数量并查看影响行数。
func ExampleMysql数据库操作类_E更新() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.E更新("UPDATE items SET qty = :qty WHERE name = :name", H{"qty": 5, "name": "茶"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中删除符合条件的单条记录。
func ExampleMysql数据库操作类_Delete() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.Delete("DELETE FROM items WHERE name = :name", H{"name": "茶"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中删除符合条件的单条记录。
func ExampleMysql数据库操作类_E删除() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.E删除("DELETE FROM items WHERE name = :name", H{"name": "茶"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中用位置参数修改数量。
func ExampleMysql数据库操作类_ExecRaw() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.ExecRaw("UPDATE items SET qty = ? WHERE name = ?", []interface{}{5, "茶"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中统计数量超过一份的商品种类。
func ExampleMysql数据库操作类_Count() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.Count("SELECT COUNT(*) FROM items WHERE qty > :n", H{"n": 1})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中统计数量超过一份的商品种类。
func ExampleMysql数据库操作类_CountRaw() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.CountRaw("SELECT COUNT(*) FROM items WHERE qty > ?", []interface{}{1})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// 1
}

// 在包内示例的内存库中开启后回滚一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_E开始事务() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.E开始事务(); err != nil {
		panic(err)
	}
	if err := db.E回滚事务(); err != nil {
		panic(err)
	}
	fmt.Println("已回滚")
	// Output:
	// 已回滚
}

// 在包内示例的内存库中提交一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_E提交事务() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.E开始事务(); err != nil {
		panic(err)
	}
	if err := db.E提交事务(); err != nil {
		panic(err)
	}
	fmt.Println("已提交")
	// Output:
	// 已提交
}

// 在包内示例的内存库中回滚一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_E回滚事务() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.E开始事务(); err != nil {
		panic(err)
	}
	if err := db.E回滚事务(); err != nil {
		panic(err)
	}
	fmt.Println("已回滚")
	// Output:
	// 已回滚
}

// 在包内示例的内存库中开启后回滚一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_BeginTransaction() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.BeginTransaction(); err != nil {
		panic(err)
	}
	if err := db.RollbackTransaction(); err != nil {
		panic(err)
	}
	fmt.Println("已回滚")
	// Output:
	// 已回滚
}

// 在包内示例的内存库中提交一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_CommitTransaction() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.BeginTransaction(); err != nil {
		panic(err)
	}
	if err := db.CommitTransaction(); err != nil {
		panic(err)
	}
	fmt.Println("已提交")
	// Output:
	// 已提交
}

// 在包内示例的内存库中回滚一个空事务。普通读写不会自动加入事务。
func ExampleMysql数据库操作类_RollbackTransaction() {
	db := exampleDB()
	defer db.E关闭数据库()
	if err := db.BeginTransaction(); err != nil {
		panic(err)
	}
	if err := db.RollbackTransaction(); err != nil {
		panic(err)
	}
	fmt.Println("已回滚")
	// Output:
	// 已回滚
}

// 在包内示例的内存库中通过模拟元数据读取列信息。
func ExampleMysql数据库操作类_GetTableInfo() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.GetTableInfo("items")
	if err != nil {
		panic(err)
	}
	field, ok := v.Get("name")
	if ok {
		fmt.Println(field["dataType"], field["comment"])
	}
	// Output:
	// text 商品名
}

// 在包内示例的内存库中读取模拟目录的表名。
func ExampleMysql数据库操作类_GetAllTableName() {
	db := exampleDB()
	defer db.E关闭数据库()
	v, err := db.GetAllTableName()
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// [items]
}

// 在包内示例的内存库中查询名称和数量。
func ExampleMySQLQueryBuilder_Get() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("name", "qty").Where("qty", ">", 1).Get()
	if err != nil {
		panic(err)
	}
	fmt.Println(v[0]["name"], v[0]["qty"])
	// Output:
	// query SELECT name, qty FROM items WHERE qty > ?
	// args [1]
	// 茶 2
}

// 在包内示例的内存库中按数量排序并读取首项。
func ExampleMySQLQueryBuilder_First() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("name").OrderBy("qty", "DESC").First()
	if err != nil {
		panic(err)
	}
	fmt.Println(v["name"])
	// Output:
	// query SELECT name FROM items ORDER BY qty DESC LIMIT 0,1
	// args []
	// 茶
}

// 在包内示例的内存库中用相同筛选条件统计总数。
func ExampleMySQLQueryBuilder_Count() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("qty", ">", 0).Paginate(5, 3).Count()
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// query SELECT count(*) as count FROM items WHERE qty > ?
	// args [0]
	// 1
}

// 在包内示例的内存库中执行显式的计数表达式。
func ExampleMySQLQueryBuilder_GetInt() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("COUNT(*)").GetInt()
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// query SELECT COUNT(*) FROM items
	// args []
	// 1
}

// 在包内示例的内存库中限定商品名称再删除。
func ExampleMySQLQueryBuilder_Delete() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("name", "=", "茶").Delete()
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// query DELETE FROM items WHERE name = ? args [茶]
	// 1
}

// 在包内示例的内存库中写入一条商品并查看新 ID。
func ExampleMySQLQueryBuilder_Insert() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Insert(H{"name": "梨"})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// INSERT INSERT INTO items (name) VALUES (?)
	// 2
}

// 在包内示例的内存库中按名称修改数量。
func ExampleMySQLQueryBuilder_Update() {
	db := exampleDB()
	defer db.E关闭数据库()
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("name", "=", "茶").Update(H{"qty": 4})
	if err != nil {
		panic(err)
	}
	fmt.Println(v)
	// Output:
	// UPDATE UPDATE items SET qty = ? WHERE name = ?
	// args [4 茶]
	// 1
}
