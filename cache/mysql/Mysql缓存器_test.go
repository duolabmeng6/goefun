package mysql

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNewMysql缓存器 无效连接串触发构造失败且不向外建立连接。
func TestNewMysql缓存器(t *testing.T) {
	testcheck.Requiref(t, testcheck.ErrOf(E打开Mysql缓存器("invalid-dsn")) != nil, "无效连接串未报错")
	defer func() {
		testcheck.Requiref(t, recover() != nil, "无效连接串应使构造失败")
	}()
	NewMysql缓存器("invalid-dsn")
}

// Test缓存后端 验证未命中、覆盖、独立键、删除和过期结果。
func Test缓存后端(t *testing.T) {
	cache, closeDB := inMemoryMySQL()
	defer closeDB()
	if v, err := cache.Get("missing"); err == nil || v != nil {
		t.Fatalf("缺失键得到 %v，错误 %v", v, err)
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

// TestE打开Mysql缓存表 在连接前拒绝非法表名，默认表和命名表的连接错误均返回给调用方。
func TestE打开Mysql缓存表(t *testing.T) {
	for _, name := range []string{"x.y", "a b", "分区`1", "_a/", "9", "\x00"} {
		if c, err := E打开Mysql缓存表("invalid-dsn", name); err == nil || c != nil || !strings.Contains(err.Error(), "表名") {
			t.Fatal(name, c, err)
		}
	}
	dsn := "goefun@unix(" + filepath.Join(t.TempDir(), "missing.sock") + ")/cache?timeout=1s"
	for _, name := range []string{"", "ecache", "订单1"} {
		if c, err := E打开Mysql缓存表(dsn, name); err == nil || c != nil || strings.Contains(err.Error(), "表名") {
			t.Fatal(name, c, err)
		}
	}
}
