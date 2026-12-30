package postgres_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/cache/postgres"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// testDB 用单连接 SQLite 在内存中执行两种数据库共用的 SQL。真实驱动由 check-postgres.sh 验证。
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	testcheck.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}

// TestE打开PostgreSQL缓存器 验证表名长度、中文、保留字、连接归属和已有表结构。
func TestE打开PostgreSQL缓存器(t *testing.T) {
	if c, err := postgres.E打开PostgreSQL缓存器(nil, ""); c != nil || err == nil {
		t.Fatal(c, err)
	}
	db := testDB(t)
	for _, name := range []string{"", "select", "_版本2", strings.Repeat("值", 21)} {
		c, err := postgres.E打开PostgreSQL缓存器(db, name)
		if err != nil {
			t.Fatal(name, err)
		}
		if err = c.Set("k", name, 60); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"1订单", "bad.table", "a-b", "a b", "a\x00b", "a\"b", "\xff", strings.Repeat("k", 64), strings.Repeat("值", 22)} {
		if c, err := postgres.E打开PostgreSQL缓存器(db, name); c != nil || err == nil {
			t.Fatalf("接受了无效表名 %q", name)
		}
	}
	for _, name := range []string{"", "select", "_版本2", strings.Repeat("值", 21)} {
		c, err := postgres.E打开PostgreSQL缓存器(db, name)
		if err != nil {
			t.Fatal(name, err)
		}
		if v, err := c.Get("k"); err != nil || v != name {
			t.Fatal(name, v, err)
		}
	}
	testcheck.NoError(t, testcheck.ErrOf(db.Exec("CREATE TABLE other (k text)")))
	testcheck.Requiref(t, testcheck.ErrOf(postgres.E打开PostgreSQL缓存器(db, "other")) != nil, "没有拒绝缺列的表")
	if err := db.Ping(); err != nil {
		t.Fatalf("打开失败后原连接池不可用 %v", err)
	}
	testcheck.NoError(t, db.Close())
	testcheck.Requiref(t, testcheck.ErrOf(postgres.E打开PostgreSQL缓存器(db, "")) != nil, "接受已关闭的连接池")
}

// TestPostgreSQL缓存器_读写 验证更新、过期清理和重复删除，特殊键中的标点保留原样。
func TestPostgreSQL缓存器_读写(t *testing.T) {
	db := testDB(t)
	c, err := postgres.E打开PostgreSQL缓存器(db, "")
	testcheck.NoError(t, err)
	const key = "订单'$2?"
	if err = c.Set(key, "待支付", 60); err != nil {
		t.Fatal(err)
	}
	if err = c.Set(key, "已支付", 120); err != nil {
		t.Fatal(err)
	}
	if err = c.Set(key, make(chan int), 60); err == nil {
		t.Fatal("接受了不可编码的值")
	}
	if v, err := c.Get(key); err != nil || v != "已支付" {
		t.Fatal(v, err)
	}
	if err = c.Set("过期", "旧值", -1); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Get("过期"); err == nil || v != nil {
		t.Fatal(v, err)
	}
	var count int
	if err = db.QueryRow("SELECT COUNT(*) FROM ecache").Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if v, err := c.Get(key); err != nil || v != "已支付" {
		t.Fatal(v, err)
	}
	if err = c.Del(key); err != nil {
		t.Fatal(err)
	}
	if err = c.Del(key); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Get(key); !errors.Is(err, cache.ErrNotFound) {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if err = c.Set(key, 0, 60); err == nil {
		t.Fatal("关闭后写入成功")
	}
	if _, err = c.Get(key); err == nil || errors.Is(err, cache.ErrNotFound) {
		t.Fatal("关闭后读取被当作未命中", err)
	}
	testcheck.Requiref(t, c.Del(key) != nil, "关闭后删除成功")
}
