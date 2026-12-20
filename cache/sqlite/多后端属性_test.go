package sqlite_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"testing"

	"github.com/duolabmeng6/goefun/v3/cache"
	filecache "github.com/duolabmeng6/goefun/v3/cache/file"
	"github.com/duolabmeng6/goefun/v3/cache/memory"
	"github.com/duolabmeng6/goefun/v3/cache/sqlite"
)

// Test后端读写属性 在相同操作序列中检查独立键、覆盖、删除、过期与极长有效期。
func Test后端读写属性(t *testing.T) {
	db, err := sqlite.E打开Sqlite缓存器(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for name, backend := range map[string]cache.E缓存接口{"内存": memory.NewMem缓存器(), "文件": filecache.NewFile缓存器(t.TempDir()), "SQLite": db} {
		t.Run(name, func(t *testing.T) {
			r := rand.New(rand.NewSource(711))
			keys := []string{"key", "k", "用户", "测试", "编号.1", "0001"}
			expected := map[string]string{}
			for step := 0; step < 240; step++ {
				key := keys[r.Intn(len(keys))]
				value := fmt.Sprintf("第%d次，键%s", step, key)
				op := r.Intn(5)
				var err error
				switch op {
				case 0:
					_, exists := expected[key]
					err = backend.Del(key)
					if !exists && os.IsNotExist(err) {
						err = nil
					}
					delete(expected, key)
				case 1:
					err = backend.Set(key, value, -1)
					delete(expected, key)
				default:
					ttl := int64(3600)
					if op == 2 {
						ttl = math.MaxInt64
					}
					err = backend.Set(key, value, ttl)
					expected[key] = value
				}
				if err != nil {
					t.Fatalf("第 %d 步 %v", step, err)
				}
				for _, k := range keys {
					got, err := backend.Get(k)
					if want, ok := expected[k]; ok {
						if err != nil || got != want {
							t.Fatalf("第 %d 步键 %q 得到 %v, %v，期望 %q", step, k, got, err, want)
						}
					} else if err == nil || got != nil {
						t.Fatalf("未命中 %q 得到 %v %v", k, got, err)
					}
				}
			}
		})
	}
}

// TestE缓存管理器_命中属性 三个后端对空值、过期、删除、覆盖和独立键使用相同约定。
func TestE缓存管理器_命中属性(t *testing.T) {
	db, err := sqlite.E打开Sqlite缓存器(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	m := cache.New缓存管理器("内存")
	for name, backend := range map[string]cache.E缓存接口{"内存": memory.NewMem缓存器(), "文件": filecache.NewFile缓存器(t.TempDir()), "SQLite": db} {
		t.Run(name, func(t *testing.T) {
			if err := m.E设置缓存器(name, backend); err != nil {
				t.Fatal(err)
			}
			c := m.E取缓存器(name)
			if err := c.E设置值("保留", "原值", 90); err != nil {
				t.Fatal(err)
			}
			if err := c.E设置值("k", nil); err != nil {
				t.Fatal(err)
			}
			if ok, err := c.E是否存在("k"); !ok || err != nil {
				t.Fatal("保存 nil", ok, err)
			}
			if v, err := c.E取值("k"); v != nil || err != nil {
				t.Fatal(v, err)
			}
			for _, key := range []string{"a", "b"} {
				if err := backend.Set(key, "过期", -1); err != nil {
					t.Fatal(err)
				}
			}
			if v, err := c.Get("a"); !errors.Is(err, cache.ErrNotFound) || v != nil {
				t.Fatal(v, err)
			}
			if ok, err := c.Exists("b"); ok || err != nil {
				t.Fatal("过期", ok, err)
			}
			if err := c.E删除("k"); err != nil {
				t.Fatal(err)
			}
			if err := c.Delete("k"); err != nil {
				t.Fatal("重复删除", err)
			}
			if ok, err := c.Exists("k"); ok || err != nil {
				t.Fatal(ok, err)
			}
			if _, err := c.Get("k"); !errors.Is(err, cache.ErrNotFound) {
				t.Fatal(err)
			}
			if v, err := c.Get("保留"); v != "原值" || err != nil {
				t.Fatal(v, err)
			}
		})
	}
}
