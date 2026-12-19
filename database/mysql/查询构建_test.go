package mysql_test

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v3/database/mysql"
)

// TestLIMIT 页码从一开始，保留前导空格。
func TestLIMIT(t *testing.T) {
	if got := mysql.LIMIT(1, 5); got != " LIMIT 0,5" {
		t.Errorf("得到 %v，期望 %v", got, " LIMIT 0,5")
	}
	if got := mysql.LIMIT(4, 6); got != " LIMIT 18,6" {
		t.Errorf("得到 %v，期望 %v", got, " LIMIT 18,6")
	}
}

// TestOrderBY 检查列名、方向、逗号和前导空格。
func TestOrderBY(t *testing.T) {
	if got := mysql.OrderBY("id", "DESC"); got != " ORDER BY id DESC" {
		t.Errorf("得到 %v，期望 %v", got, " ORDER BY id DESC")
	}
	if got := mysql.OrderBY("name", "ASC", "id", "DESC"); got != " ORDER BY name ASC, id DESC" {
		t.Errorf("得到 %v，期望 %v", got, " ORDER BY name ASC, id DESC")
	}
}

// TestNewMysql数据库操作类 新实例没有可提交或回滚的事务。
func TestNewMysql数据库操作类(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if db.CommitTransaction() == nil || db.RollbackTransaction() == nil {
		t.Fatal("新实例不应有活动事务")
	}
}

// TestMysql数据库操作类_Connect 在连接前拒绝格式无效的数据源。
func TestMysql数据库操作类_Connect(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if err := db.Connect("invalid-dsn"); err == nil {
		db.E关闭数据库()
		t.Fatal("缺少数据源分隔符应返回错误")
	}
}

// TestMysql数据库操作类_E连接数据库 在连接前拒绝格式无效的数据源。
func TestMysql数据库操作类_E连接数据库(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if err := db.E连接数据库("invalid-dsn"); err == nil {
		db.E关闭数据库()
		t.Fatal("缺少数据源分隔符应返回错误")
	}
}

// TestNewMySQLQueryBuilder 核对生成的语句和占位符的参数顺序。
func TestNewMySQLQueryBuilder(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").ToSQL()
	wantSQL := "SELECT * FROM items"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestNewMySQL查询构建器 核对生成的语句和占位符的参数顺序。
func TestNewMySQL查询构建器(t *testing.T) {
	q := mysql.NewMySQL查询构建器(mysql.NewMysql数据库操作类())
	sqlText, args := q.From("items").Select("name").ToSQL()
	wantSQL := "SELECT name FROM items"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_Select 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_Select(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Select("name", "qty").ToSQL()
	wantSQL := "SELECT name, qty FROM items"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_From 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_From(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.Select("name").From("old").Where("qty", ">", 1).From("items").ToSQL()
	wantSQL := "SELECT name FROM items"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
	next, _ := q.OrderBy("qty").Limit(1, 2).From("other").ToSQL()
	if got := next; got != "SELECT name FROM other" {
		t.Errorf("得到 %v，期望 %v", got, "SELECT name FROM other")
	}
}

// TestMySQLQueryBuilder_Where 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_Where(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("qty", ">", 2).ToSQL()
	wantSQL := "SELECT * FROM items WHERE qty > ?"
	wantArgs := []interface{}{2}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_OrWhere 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_OrWhere(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("name", "=", "茶").OrWhere("name", "=", "梨").ToSQL()
	wantSQL := "SELECT * FROM items WHERE name = ? OR name = ?"
	wantArgs := []interface{}{"茶", "梨"}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_OrderBy 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_OrderBy(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").OrderBy("qty", "DESC").ToSQL()
	wantSQL := "SELECT * FROM items ORDER BY qty DESC"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_Limit 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_Limit(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Limit(5, 10).ToSQL()
	wantSQL := "SELECT * FROM items LIMIT 5,10"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}

// TestMySQLQueryBuilder_Paginate 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_Paginate(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Paginate(10, 2).ToSQL()
	wantSQL := "SELECT * FROM items LIMIT 10,10"
	wantArgs := []interface{}{}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
	first, _ := q.Paginate(10, 0).ToSQL()
	if got := first; got != "SELECT * FROM items LIMIT 0,10" {
		t.Errorf("得到 %v，期望 %v", got, "SELECT * FROM items LIMIT 0,10")
	}
}

// TestMySQLQueryBuilder_ToSQL 核对生成的语句和占位符的参数顺序。
func TestMySQLQueryBuilder_ToSQL(t *testing.T) {
	q := mysql.NewMySQLQueryBuilder()
	sqlText, args := q.From("items").Where("qty", ">", 2).Where("qty", "<", 6).OrWhere("name", "=", "梨").Limit(0, 3).ToSQL()
	wantSQL := "SELECT * FROM items WHERE qty > ? AND qty < ? OR name = ? LIMIT 0,3"
	wantArgs := []interface{}{2, 6, "梨"}
	if sqlText != wantSQL || !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("得到 %q %v，期望 %q %v", sqlText, args, wantSQL, wantArgs)
	}
}
