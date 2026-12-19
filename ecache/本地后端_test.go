package ecache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/gorm/logger"
)

// TestNewMysql缓存器 无效连接串触发构造失败且不向外建立连接。
func TestNewMysql缓存器(t *testing.T) {
	previous := logger.Default
	defer func() { logger.Default = previous }()
	logger.Default = logger.Discard
	defer func() {
		if recover() == nil {
			t.Fatal("无效连接串应使构造失败")
		}
	}()
	NewMysql缓存器("invalid-dsn")
}

// Test缓存后端 对照未命中、设置、读取、删除和过期结果，数据库使用内存 SQLite。
func Test缓存后端(t *testing.T) {
	local := NewSqlite缓存器(":memory:")
	db, err := local.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sqlCache, closeDB := inMemoryMySQL()
	defer closeDB()
	for name, cache := range map[string]缓存接口{
		"mem":         NewMem缓存器(),
		"file":        NewFile缓存器(t.TempDir() + string(os.PathSeparator)),
		"sqlite":      local,
		"mysql-local": sqlCache,
	} {
		t.Run(name, func(t *testing.T) {
			if v, err := cache.Get("missing"); err == nil || v != nil {
				t.Fatalf("缺失键得到 %v，错误 %v", v, err)
			}
			if err := cache.Set("fruit", "梨", 60); err != nil {
				t.Fatal(err)
			}
			if v, err := cache.Get("fruit"); err != nil || v != "梨" {
				t.Fatalf("命中 %v，错误 %v", v, err)
			}
			if err := cache.Del("fruit"); err != nil {
				t.Fatal(err)
			}
			if _, err := cache.Get("fruit"); err == nil {
				t.Error("删除后仍然命中")
			}
			if err := cache.Set("expired", true, -10); err != nil {
				t.Fatal(err)
			}
			if value, err := cache.Get("expired"); err == nil || !strings.Contains(err.Error(), "过期") || value != nil {
				t.Fatalf("过期返回 %v，错误 %v", value, err)
			}
		})
	}
}

// TestFile缓存器_持久化 使用独立实例验证文件可重读、损坏数据与无法编码的值。
func TestFile缓存器_持久化(t *testing.T) {
	dir := t.TempDir()
	prefix := dir + string(os.PathSeparator)
	first := NewFile缓存器(prefix)
	if err := first.Set("bad", make(chan int), 30); err == nil {
		t.Error("通道无法序列化")
	}
	if err := first.Set("n", 42, 30); err != nil {
		t.Fatal(err)
	}
	second := NewFile缓存器(prefix)
	if got, err := second.Get("n"); err != nil || got != float64(42) {
		t.Fatalf("数字 %v，错误 %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "n"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Get("n"); err == nil {
		t.Fatal("损坏文件应返回错误")
	}
}
