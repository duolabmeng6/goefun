package sqlcache

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	_ "github.com/mattn/go-sqlite3"
)

// Test读写更新 用真实的 SQLite 表检查列名、条件更新、过期清理和错误。
func Test读写更新(t *testing.T) {
	db, err := Open("sqlite3", ":memory:")
	testcheck.NoError(t, err)
	defer db.Close()
	testcheck.Requiref(t, testcheck.ErrOf(db.Get("miss", false)) != nil, "未命中时应返回错误")
	testcheck.NoError(t, db.Set("a", "旧", -10))
	testcheck.NoError(t, db.Set("b", "乙", 60))
	testcheck.NoError(t, db.Set("a", "新", 60))
	if got, err := db.Get("a", false); err != nil || got != "新" {
		t.Fatalf("覆盖 %v %v", got, err)
	}
	if got, err := db.Get("b", false); err != nil || got != "乙" {
		t.Fatalf("独立键 %v %v", got, err)
	}
	testcheck.NoError(t, db.Set("a", 0, -10))
	if _, err := db.Get("a", false); err == nil || !strings.Contains(err.Error(), "过期") {
		t.Fatalf("过期 %v", err)
	}
	if _, err := db.Get("a", false); err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("清理 %v", err)
	}
	testcheck.NoError(t, db.Del("b"))
	testcheck.Requiref(t, db.Set("x", make(chan int), 10) != nil, "无法编码的值应返回错误")
	testcheck.NoError(t, testcheck.ErrOf(db.db.Exec("INSERT INTO ecache(k,v) VALUES(?,?)", "x", "{")))
	testcheck.Requiref(t, testcheck.ErrOf(db.Get("x", false)) != nil, "损坏记录应返回错误")
	testcheck.NoError(t, db.Close())
	testcheck.Requiref(t, db.Del("x") != nil, "连接关闭后应报告错误")
}

// 示例使用独立的内存数据库，退出时释放资源。
func ExampleOpen() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c != nil)
	// Output:
	// true
}

// 写入后覆盖原值。
func ExampleStore_Set() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c.Set("颜色", "红", 60) == nil, c.Set("颜色", "蓝", 60) == nil)
	// Output:
	// true true
}

// 在值过期前读取。
func ExampleStore_Get() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	if err := c.Set("颜色", "蓝", 60); err != nil {
		panic(err)
	}
	value, err := c.Get("颜色", false)
	fmt.Println(value, err)
	// Output:
	// 蓝 <nil>
}

// 删除不存在的记录也成功。
func ExampleStore_Del() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c.Del("颜色") == nil)
	// Output:
	// true
}

// 手动关闭连接池。
func ExampleStore_Close() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Close() == nil)
	// Output:
	// true
}
