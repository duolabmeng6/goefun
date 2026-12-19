package ecache_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecache"
	"github.com/gomodule/redigo/redis"
)

// TestRedis缓存器_命令 检查连接、SET EX 秒数、JSON 类型、缺失值、命令错误和删除效果。
func TestRedis缓存器_命令(t *testing.T) {
	address, closeServer := localRedis()
	defer closeServer()
	cache := ecache.NewRedis缓存器(address, "", 0)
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
	cache := ecache.NewRedis缓存器("127.0.0.1", "", 0)
	if err := cache.Del("missing"); err == nil {
		t.Error("缺少端口应返回连接错误")
	}
}
