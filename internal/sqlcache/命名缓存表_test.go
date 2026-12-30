package sqlcache

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	_ "github.com/mattn/go-sqlite3"
)

// TestUsePostgres 用内存数据库验证调用方连接池和独立表。真实 PostgreSQL 验证见集成脚本。
func TestUsePostgres(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	testcheck.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	testcheck.Requiref(t, testcheck.ErrOf(UsePostgres(nil, "")) != nil, "接受 nil 连接池")
	testcheck.Requiref(t, testcheck.ErrOf(UsePostgres(db, "a.b")) != nil, "接受了包含模式的表名")
	c, err := UsePostgres(db, "商品")
	testcheck.NoError(t, err)
	testcheck.NoError(t, c.Set("键", "值", 60))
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
