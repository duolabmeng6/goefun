package sqlcache

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// TestUsePostgres 用内存数据库验证调用方连接池和独立表。真实 PostgreSQL 验证见集成脚本。
func TestUsePostgres(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := UsePostgres(nil, ""); err == nil {
		t.Fatal("接受 nil 连接池")
	}
	if _, err := UsePostgres(db, "a.b"); err == nil {
		t.Fatal("接受了包含模式的表名")
	}
	c, err := UsePostgres(db, "商品")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Set("键", "值", 60); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM 商品").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

// 使用临时连接池演示如何拒绝无效表名。
func ExampleUsePostgres() {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	_, err = UsePostgres(db, "含 空格")
	fmt.Println(err != nil)
	// Output:
	// true
}

// TestOpenMySQLTable 无效名称和不存在的临时数据库套接字均应得到错误。
func TestOpenMySQLTable(t *testing.T) {
	dsn := "goefun@unix(" + filepath.Join(t.TempDir(), "missing.sock") + ")/cache?timeout=1s"
	for _, name := range []string{"bad.table", "cache", "ecache", ""} {
		if c, err := OpenMySQLTable(dsn, name); err == nil || c != nil {
			t.Fatal(name, c, err)
		}
	}
}

// 使用无效表名演示连接前的校验。
func ExampleOpenMySQLTable() {
	_, err := OpenMySQLTable("", "1号")
	fmt.Println(err != nil)
	// Output:
	// true
}
