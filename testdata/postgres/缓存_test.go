// Package postgres_test 只由 scripts/check-postgres.sh 复制到隔离模块并连接临时容器。
package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/cache/postgres"
	_ "github.com/lib/pq"
)

// connect 只允许测试容器使用的随机回环地址。数据库凭据由运行脚本产生。
func connect(t *testing.T) *sql.DB {
	t.Helper()
	host, port, err := net.SplitHostPort(os.Getenv("GOEFUN_TEST_POSTGRES"))
	n, e := strconv.Atoi(port)
	if err != nil || e != nil || host != "127.0.0.1" || n < 1024 || n > 65535 || n == 5432 {
		t.Fatal("请使用 bash scripts/check-postgres.sh")
	}
	db, err := sql.Open("postgres", fmt.Sprintf("host=127.0.0.1 port=%d user=goefun dbname=goefun_ci password=%s sslmode=disable connect_timeout=5", n, os.Getenv("POSTGRES_PASSWORD")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Test真实缓存 按管理器读写和删除，直接查询表验证默认表名、永久保存和过期清理。
func Test真实缓存(t *testing.T) {
	db := connect(t)
	c, err := postgres.E打开PostgreSQL缓存器(db, "")
	if err != nil {
		t.Fatal(err)
	}
	m := cache.New缓存管理器("postgresql")
	if err = m.SetStorage("postgresql", c); err != nil {
		t.Fatal(err)
	}
	const key = "订单'开票📦"
	if ok, err := m.Exists(key); ok || err != nil {
		t.Fatal(ok, err)
	}
	typed := cache.New缓存类(c)
	for _, id := range []int64{1<<53 + 1, math.MaxInt64, math.MinInt64 + 1} {
		if err = c.Set(key, id, 120); err != nil || typed.GetInt(key) != id || typed.GetFloat(key) != float64(id) {
			t.Fatal("订单号", id, err)
		}
	}
	if err = m.Set(key, "短期", 120); err != nil {
		t.Fatal(err)
	}
	if err = m.Set(key, "长期"); err != nil {
		t.Fatal(err)
	}
	var end int64
	if err = db.QueryRow("SELECT end_time FROM ecache WHERE k=$1", key).Scan(&end); err != nil || end != math.MaxInt64 {
		t.Fatal(end, err)
	}
	if v, err := m.Get(key); err != nil || v != "长期" {
		t.Fatal(v, err)
	}
	if err = c.Set(key, "过期", -1); err != nil {
		t.Fatal(err)
	}
	if _, err = m.Get(key); !errors.Is(err, cache.ErrNotFound) {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT end_time FROM ecache WHERE k=$1", key).Scan(&end); err != sql.ErrNoRows {
		t.Fatal("未清理过期行", err)
	}
	if err = m.Set(key, nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists(key); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err = m.Delete(key); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists(key); ok || err != nil {
		t.Fatal(ok, err)
	}
}

// Test已有表权限 首次准备由表所有者完成。切换为没有建表权限的角色后复用同一张表。
func Test已有表权限(t *testing.T) {
	db := connect(t)
	db.SetMaxOpenConns(1)
	c, err := postgres.E打开PostgreSQL缓存器(db, "商品_价格")
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Set("货号", "甲", 60); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"CREATE TABLE partial (k text PRIMARY KEY)",
		"CREATE ROLE cache_rw",
		"GRANT SELECT ON TABLE partial TO cache_rw",
		"GRANT USAGE ON SCHEMA public TO cache_rw",
		"GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE 商品_价格 TO cache_rw",
		"SET ROLE cache_rw",
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = postgres.E打开PostgreSQL缓存器(db, "禁止新建"); err == nil {
		t.Fatal("测试角色应没有建表权限")
	}
	var state interface{ SQLState() string }
	if _, err := postgres.E打开PostgreSQL缓存器(db, "partial"); !errors.As(err, &state) || state.SQLState() != "42703" {
		t.Fatal("缺列错误被建表权限错误掩盖", err)
	}
	other, err := postgres.E打开PostgreSQL缓存器(db, "商品_价格")
	if err != nil {
		t.Fatal(err)
	}
	if v, err := other.Get("货号"); err != nil || v != "甲" {
		t.Fatal(v, err)
	}
	if err = other.Set("货号", "乙", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := other.Get("货号"); err != nil || v != "乙" {
		t.Fatal(v, err)
	}
	if err = other.Del("货号"); err != nil {
		t.Fatal(err)
	}
}

// Test并发覆盖 两张仅大小写不同的表使用相同键，多连接覆盖时每张表都只有自己的一条记录。
func Test并发覆盖(t *testing.T) {
	db := connect(t)
	db.SetMaxOpenConns(4)
	for _, name := range []string{"Orders", "orders"} {
		c, err := postgres.E打开PostgreSQL缓存器(db, name)
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for n := 0; n < 8; n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 12; i++ {
					if err := c.Set("同名", name, 60); err != nil {
						t.Error(err)
						return
					}
				}
			}()
		}
		wg.Wait()
	}
	for _, name := range []string{"Orders", "orders"} {
		c, err := postgres.E打开PostgreSQL缓存器(db, name)
		if err != nil {
			t.Fatal(err)
		}
		if value, err := c.Get("同名"); err != nil || value != name {
			t.Fatal(name, value, err)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM \"" + name + "\"").Scan(&count); err != nil || count != 1 {
			t.Fatal(name, count, err)
		}
	}
}

// Test清理时续期 在提交续期之前等待读取方因清理旧记录而阻塞，再验证条件删除不会误删新值。
func Test清理时续期(t *testing.T) {
	db := connect(t)
	c, err := postgres.E打开PostgreSQL缓存器(db, "renew")
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Set("k", "旧", -1); err != nil {
		t.Fatal(err)
	}
	if err = c.Set("source", "新", 3600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var pid int
	if err = tx.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, "UPDATE renew SET (v,end_time)=(SELECT v,end_time FROM renew WHERE k='source') WHERE k='k'"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := c.Get("k")
		done <- err
	}()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for blocked := false; !blocked; {
		select {
		case err := <-done:
			t.Fatalf("清理没有等待续期事务 %v", err)
		case <-ctx.Done():
			t.Fatal("未等到清理旧行", ctx.Err())
		case <-tick.C:
			err = db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1 = ANY(pg_blocking_pids(pid)))", pid).Scan(&blocked)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("不应命中过期的旧值")
		}
	case <-ctx.Done():
		t.Fatal("清理操作未结束", ctx.Err())
	}
	if v, err := c.Get("k"); v != "新" || err != nil {
		t.Fatal("续期后数据丢失", v, err)
	}
}
