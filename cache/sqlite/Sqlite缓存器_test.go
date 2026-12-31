package sqlite

import (
	"strings"
	"testing"

	wrapper "github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test缓存后端 验证未命中、覆盖、独立键、删除和过期结果。
func Test缓存后端(t *testing.T) {
	cache := NewSqlite缓存器(":memory:")
	defer cache.Close()
	if v, err := cache.Get("missing"); err == nil || v != nil {
		t.Fatalf("缺失键得到 %v，错误 %v", v, err)
	}
	typed := wrapper.New缓存类(cache)
	for _, id := range []int64{1<<53 + 1, 1<<63 - 1, -1<<63 + 1} {
		testcheck.NoError(t, cache.Set("fruit", id, 60))
		testcheck.Equal(t, typed.GetInt("fruit"), id)
		testcheck.Equal(t, typed.GetFloat("fruit"), float64(id))
	}
	testcheck.NoError(t, cache.Set("fruit", "梨", 60))
	if v, err := cache.Get("fruit"); err != nil || v != "梨" {
		t.Fatalf("命中 %v，错误 %v", v, err)
	}
	testcheck.NoError(t, cache.Set("jinzhu", "不相关", 60))
	testcheck.NoError(t, cache.Set("fruit", "李", 60))
	if v, err := cache.Get("fruit"); err != nil || v != "李" {
		t.Fatalf("覆盖 %v %v", v, err)
	}
	if v, err := cache.Get("jinzhu"); err != nil || v != "不相关" {
		t.Fatalf("独立键 %v %v", v, err)
	}
	testcheck.NoError(t, cache.Del("fruit"))
	testcheck.Checkf(t, testcheck.ErrOf(cache.Get("fruit")) != nil, "删除后仍然命中")
	testcheck.NoError(t, cache.Set("expired", true, -10))
	if value, err := cache.Get("expired"); err == nil || !strings.Contains(err.Error(), "过期") || value != nil {
		t.Fatalf("过期返回 %v，错误 %v", value, err)
	}
}

// Test关闭后操作 验证数据库错误和编码错误对调用者可见。
func Test关闭后操作(t *testing.T) {
	c, err := E打开Sqlite缓存器(":memory:")
	testcheck.NoError(t, err)
	testcheck.Requiref(t, c.Set("bad", make(chan int), 60) != nil, "忽略编码错误")
	testcheck.NoError(t, c.Close())
	testcheck.Requiref(t, c.Set("key", true, 60) != nil && c.Del("key") != nil, "关闭后仍可写")
	testcheck.Requiref(t, testcheck.ErrOf(c.Get("key")) != nil, "关闭后仍可读")
}
