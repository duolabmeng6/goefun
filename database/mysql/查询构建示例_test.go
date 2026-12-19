package mysql_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/database/mysql"
)

// 预览第三页、每页十条的分页片段。
func ExampleLIMIT() {
	fmt.Printf("%q\n", mysql.LIMIT(3, 10))
	// Output:
	// " LIMIT 20,10"
}

// 组合两个受控的排序字段。
func ExampleOrderBY() {
	fmt.Printf("%q\n", mysql.OrderBY("name", "ASC", "id", "DESC"))
	// Output:
	// " ORDER BY name ASC, id DESC"
}

// 创建对象并在建立连接前检查事务状态。
func ExampleNewMysql数据库操作类() {
	db := mysql.NewMysql数据库操作类()
	fmt.Println(db.CommitTransaction() != nil)
	// Output:
	// true
}

// 先处理无效数据源的错误，本例不连接外部服务。
func ExampleMysql数据库操作类_Connect() {
	db := mysql.NewMysql数据库操作类()
	err := db.Connect("invalid-dsn")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 先处理无效数据源的错误，本例不连接外部服务。
func ExampleMysql数据库操作类_E连接数据库() {
	db := mysql.NewMysql数据库操作类()
	err := db.E连接数据库("invalid-dsn")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 只预览 SQL，无需数据库连接。
func ExampleNewMySQLQueryBuilder() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items []
}

// 绑定操作对象后先查看语句。
func ExampleNewMySQL查询构建器() {
	q := mysql.NewMySQL查询构建器(mysql.NewMysql数据库操作类())
	sqlText, args := q.From("items").Select("name").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT name FROM items []
}

// 只读取名称与数量两列。
func ExampleMySQLQueryBuilder_Select() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Select("name", "qty").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT name, qty FROM items []
}

// 切换表名时保留选列并清除旧条件。
func ExampleMySQLQueryBuilder_From() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.Select("name").From("old").Where("qty", ">", 1).From("items").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT name FROM items []
}

// 分别获取带占位符的查询和绑定值。
func ExampleMySQLQueryBuilder_Where() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("qty", ">", 2).ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items WHERE qty > ? [2]
}

// 组合两个可选的匹配条件。
func ExampleMySQLQueryBuilder_OrWhere() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("name", "=", "茶").OrWhere("name", "=", "梨").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items WHERE name = ? OR name = ? [茶 梨]
}

// 将列名和排序方向用空格连接。
func ExampleMySQLQueryBuilder_OrderBy() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").OrderBy("qty", "DESC").ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items ORDER BY qty DESC []
}

// 跳过前五条后最多取十条。
func ExampleMySQLQueryBuilder_Limit() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Limit(5, 10).ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items LIMIT 5,10 []
}

// 查询第二页，每页十条。
func ExampleMySQLQueryBuilder_Paginate() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Paginate(10, 2).ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items LIMIT 10,10 []
}

// 同时查看多条件查询和参数顺序。
func ExampleMySQLQueryBuilder_ToSQL() {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("qty", ">", 2).Where("qty", "<", 6).OrWhere("name", "=", "梨").Limit(0, 3).ToSQL()
	fmt.Println(sqlText, args)
	// Output:
	// SELECT * FROM items WHERE qty > ? AND qty < ? OR name = ? LIMIT 0,3 [2 6 梨]
}
