package esqlite_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/esqlite"
	"gorm.io/gorm"
)

// memoryDB 为每个测试打开独立的内存库并在结束时关闭。
func memoryDB(t *testing.T) *esqlite.ESqlite {
	t.Helper()
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.E关闭数据库(); err != nil {
			t.Error(err)
		}
	})
	return db
}

// TestNewESqlite 两个实例各自维护独立的连接。
func TestNewESqlite(t *testing.T) {
	db := memoryDB(t)
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		t.Fatal(err)
	}
	other := memoryDB(t)
	if _, err := other.E执行查询SQL("SELECT name FROM items"); err == nil {
		t.Fatal("内存数据库应相互独立")
	}
}

// TestESqlite_E打开数据库 验证关闭后重新打开仍保留表中的数据。
func TestESqlite_E打开数据库(t *testing.T) {
	db := esqlite.NewESqlite()
	file := filepath.Join(t.TempDir(), "demo.db")
	if err := db.E打开数据库(file); err != nil {
		t.Fatal(err)
	}
	if err := db.E执行SQL("CREATE TABLE items AS SELECT 42 AS n"); err != nil {
		t.Fatal(err)
	}
	if err := db.E关闭数据库(); err != nil {
		t.Fatal(err)
	}
	if err := db.E打开数据库(file); err != nil {
		t.Fatal(err)
	}
	defer db.E关闭数据库()
	rows, err := db.E执行查询SQL("SELECT n FROM items")
	if err != nil || len(rows) != 1 || rows[0]["n"] != "42" {
		t.Fatalf("重开后得到 %v，错误 %v", rows, err)
	}
}

// TestESqlite_E打开内存数据库 关闭后再打开会获得全新的内存数据库。
func TestESqlite_E打开内存数据库(t *testing.T) {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		t.Fatal(err)
	}
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		t.Fatal(err)
	}
	if err := db.E关闭数据库(); err != nil {
		t.Fatal(err)
	}
	if err := db.E打开内存数据库(); err != nil {
		t.Fatal(err)
	}
	defer db.E关闭数据库()
	rows, err := db.E执行查询SQL("SELECT name FROM sqlite_master WHERE name='items'")
	if err != nil || len(rows) != 0 {
		t.Fatalf("表仍存在 %v，错误 %v", rows, err)
	}
}

// TestESqlite_E关闭数据库 关闭连接后查询返回错误。
func TestESqlite_E关闭数据库(t *testing.T) {
	db := esqlite.NewESqlite()
	if err := db.E打开内存数据库(); err != nil {
		t.Fatal(err)
	}
	if err := db.E关闭数据库(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.E执行查询SQL("SELECT 1"); err == nil {
		t.Error("关闭后仍可访问")
	}
}

// TestESqlite_E执行SQL 建表成功，重复建表返回错误。
func TestESqlite_E执行SQL(t *testing.T) {
	db := memoryDB(t)
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		t.Fatal(err)
	}
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err == nil {
		t.Fatal("重复建表应返回错误")
	}
}

// TestESqlite_E执行查询SQL 对照数字、二进制、NULL、空结果和失败查询。
func TestESqlite_E执行查询SQL(t *testing.T) {
	db := memoryDB(t)
	rows, err := db.E执行查询SQL("SELECT 4 AS n, x'4869' AS b, NULL AS x")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rows, []map[string]interface{}{{"n": "4", "b": "Hi", "x": "<nil>"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if rows, err = db.E执行查询SQL("SELECT 1 WHERE 0"); err != nil || len(rows) != 0 {
		t.Errorf("空结果 %v，错误 %v", rows, err)
	}
	if _, err = db.E执行查询SQL("SELECT * FROM absent"); err == nil {
		t.Error("缺失表应报错")
	}
}

// TestESqlite_E执行事务 回调错误会回滚，成功写入的记录可见。
func TestESqlite_E执行事务(t *testing.T) {
	db := memoryDB(t)
	if err := db.E执行SQL("CREATE TABLE items (name TEXT)"); err != nil {
		t.Fatal(err)
	}
	cancel := errors.New("取消")
	for _, v := range []string{"保留", "撤回"} {
		err := db.E执行事务(func(tx *gorm.DB) error {
			if err := tx.Exec("INSERT INTO items VALUES (?)", v).Error; err != nil {
				return err
			}
			if v == "撤回" {
				return cancel
			}
			return nil
		})
		if v == "撤回" && !errors.Is(err, cancel) || v == "保留" && err != nil {
			t.Fatalf("%s 的事务返回 %v", v, err)
		}
	}
	rows, err := db.E执行查询SQL("SELECT name FROM items")
	if err != nil || len(rows) != 1 || rows[0]["name"] != "保留" {
		t.Fatalf("事务结果 %v，错误 %v", rows, err)
	}
}
