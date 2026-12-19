package sqlite_test

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/duolabmeng6/goefun/v3/database/sqlite"
)

// Test连接生命周期属性 验证未打开、打开失败、重复打开、关闭和再次打开的状态边界。
func Test连接生命周期属性(t *testing.T) {
	db := sqlite.NewESqlite()
	for i := 0; i < 8; i++ {
		if db.E执行SQL("SELECT 1") == nil || db.E执行事务(nil) == nil {
			t.Fatal("未打开却可以执行操作")
		}
		if _, err := db.E执行查询SQL("SELECT 1"); err == nil {
			t.Fatal("未打开却可以查询")
		}
		if err := db.E关闭数据库(); err != nil {
			t.Fatalf("重复关闭 %v", err)
		}
		if db.E打开数据库(t.TempDir()) == nil {
			t.Fatal("应拒绝目录")
		}
		if err := db.E打开内存数据库(); err != nil {
			t.Fatal(err)
		}
		if db.E执行事务(nil) == nil {
			t.Fatal("允许空回调")
		}
		if err := db.E执行SQL("CREATE TABLE items (k INTEGER)"); err != nil {
			t.Fatal(err)
		}
		if err := db.E打开内存数据库(); err == nil {
			t.Fatal("重复打开覆盖当前连接")
		}
		if _, err := db.E执行查询SQL("SELECT * FROM items"); err != nil {
			t.Fatal("原连接被替换")
		}
		if err := db.E关闭数据库(); err != nil {
			t.Fatal(err)
		}
	}
}

// Test事务行属性 交替提交和撤回，比较整数、字节、NULL 和行数，避免后续扫描覆盖前一行。
func Test事务行属性(t *testing.T) {
	db := memoryDB(t)
	if err := db.E执行SQL("CREATE TABLE records(k INTEGER PRIMARY KEY, v BLOB)"); err != nil {
		t.Fatal(err)
	}
	cancel := errors.New("撤回")
	var keys []int
	for i := 0; i < 48; i++ {
		rollback := i%3 == 1
		err := db.E执行事务(func(tx *gorm.DB) error {
			if err := tx.Exec("INSERT INTO records VALUES (?,?)", i, []byte{byte(i), 255}).Error; err != nil {
				return err
			}
			if rollback {
				return cancel
			}
			return nil
		})
		if rollback {
			if !errors.Is(err, cancel) {
				t.Fatalf("第 %d 轮取消未传出 %v", i, err)
			}
		} else if err != nil {
			t.Fatal(err)
		} else {
			keys = append(keys, i)
		}
		rows, err := db.E执行查询SQL("SELECT k, v, NULL AS missing FROM records ORDER BY k")
		if err != nil || len(rows) != len(keys) {
			t.Fatalf("轮次 %d 得到 %d 行，错误 %v", i, len(rows), err)
		}
		for j, k := range keys {
			if row := rows[j]; row["k"] != strconv.Itoa(k) || row["v"] != string([]byte{byte(k), 255}) || row["missing"] != "<nil>" {
				t.Fatalf("第 %d 行 %v", j, row)
			}
		}
	}
}

// Test内存数据库并发可见属性 多个协程查询同一实例，不能因为连接池选择而跳到另一个空的内存库。
func Test内存数据库并发可见属性(t *testing.T) {
	db := memoryDB(t)
	if err := db.E执行SQL("CREATE TABLE shared AS SELECT 23 AS n"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 24; j++ {
				rows, err := db.E执行查询SQL(fmt.Sprintf("SELECT n,%d AS id FROM shared", id))
				if err != nil || len(rows) != 1 || rows[0]["n"] != "23" || rows[0]["id"] != strconv.Itoa(id) {
					t.Errorf("协程 %d 第 %d 次 %v 行，错误 %v", id, j, len(rows), err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
