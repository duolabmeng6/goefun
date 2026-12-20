package redis_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gomodule/redigo/redis"

	"github.com/duolabmeng6/goefun/v2/cache"
	rediscache "github.com/duolabmeng6/goefun/v2/cache/redis"
)

// TestRedis缓存器_命令 检查连接、SET EX 秒数、JSON 类型、缺失值、命令错误和删除效果。
func TestRedis缓存器_命令(t *testing.T) {
	address, closeServer := localRedis()
	defer closeServer()
	cache := rediscache.NewRedis缓存器(address, "", 0)
	defer cache.Close()
	if _, err := cache.Get("item"); !errors.Is(err, redis.ErrNil) {
		t.Fatalf("未命中得到 %v", err)
	}
	if err := cache.Set("item", "茶", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := cache.Get("item"); err != nil || v != "茶" {
		t.Fatalf("回读 %v，错误 %v", v, err)
	}
	if err := cache.Set("item", "无效", 0); err == nil || !strings.Contains(err.Error(), "EX 60") {
		t.Fatalf("命令错误未传出 %v", err)
	}
	if err := cache.Del("item"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get("item"); !errors.Is(err, redis.ErrNil) {
		t.Errorf("删除后读取 %v", err)
	}
	if err := cache.Set("flag", true, 60); err != nil {
		t.Fatal(err)
	}
	if v, err := cache.Get("flag"); err != nil || v != true {
		t.Errorf("布尔值 %v，错误 %v", v, err)
	}
}

// TestNewRedis缓存器 构造函数延迟连接，缺少端口时由首次命令返回错误。
func TestNewRedis缓存器(t *testing.T) {
	cache := rediscache.NewRedis缓存器("127.0.0.1", "", 0)
	defer cache.Close()
	if err := cache.Del("missing"); err == nil {
		t.Error("缺少端口应返回连接错误")
	}
}

// Test编码与关闭 检查编码失败先于建连，关闭后不再请求新连接。
func Test编码与关闭(t *testing.T) {
	c := rediscache.NewRedis缓存器("127.0.0.1", "", 0)
	if err := c.Set("bad", make(chan int), 60); err == nil || !strings.Contains(err.Error(), "json:") {
		t.Fatalf("编码错误 %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Del("bad"); err == nil {
		t.Fatal("关闭后命令仍然成功")
	}
}

// TestRedis缓存器_SetForever 验证永久写入与带秒数的写入可以互相覆盖。
func TestRedis缓存器_SetForever(t *testing.T) {
	address, stop := localRedis()
	defer stop()
	r := rediscache.NewRedis缓存器(address, "", 0)
	defer r.Close()
	if err := r.SetForever("k", "不限时"); err != nil {
		t.Fatal(err)
	}
	if v, err := r.Get("k"); err != nil || v != "不限时" {
		t.Fatal(v, err)
	}
	m := cache.New缓存管理器("redis")
	if err := m.SetStorage("redis", r); err != nil {
		t.Fatal(err)
	}
	if err := m.Set("k", "限时", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := m.Get("k"); err != nil || v != "限时" {
		t.Fatal(v, err)
	}
	if err := m.Set("k", nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists("k"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := m.Delete("k"); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists("k"); ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := m.Set("k", make(chan int)); err == nil {
		t.Fatal("未返回编码错误")
	}
}

// TestRedis缓存器_IsMiss 服务端返回空回复表示未命中，连接失败应交给调用方。
func TestRedis缓存器_IsMiss(t *testing.T) {
	r := rediscache.NewRedis缓存器("127.0.0.1", "", 0)
	defer r.Close()
	if !r.IsMiss(redis.ErrNil) || r.IsMiss(nil) {
		t.Fatal("未命中识别有误")
	}
	m := cache.New缓存管理器("redis")
	if err := m.SetStorage("redis", r); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists("缺少"); ok || err == nil || r.IsMiss(err) {
		t.Fatal(ok, err)
	}
}
