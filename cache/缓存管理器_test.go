package cache_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v3/cache"
	"github.com/duolabmeng6/goefun/v3/cache/file"
	"github.com/duolabmeng6/goefun/v3/cache/memory"
	"github.com/duolabmeng6/goefun/v3/cache/sqlite"
)

// TestNew缓存管理器 验证默认名称、未注册错误和两个注册表的隔离。
func TestNew缓存管理器(t *testing.T) {
	m := cache.New缓存管理器("")
	if err := m.SetStorage("file", memory.NewMem缓存器()); err != nil {
		t.Fatal(err)
	}
	if err := m.Set("语言", "中文"); err != nil {
		t.Fatal(err)
	}
	for _, other := range []*cache.E缓存管理器{cache.New缓存管理器("file"), m.GetStorage("未注册"), {}} {
		if v, err := other.Get("语言"); v != nil || !errors.Is(err, cache.ErrStorageNotFound) {
			t.Fatalf("读取未配置的缓存器 %v %v", v, err)
		}
		if err := other.Set("语言", "覆盖"); !errors.Is(err, cache.ErrStorageNotFound) {
			t.Fatalf("写入未配置的缓存器 %v", err)
		}
		if ok, err := other.Exists("语言"); ok || !errors.Is(err, cache.ErrStorageNotFound) {
			t.Fatalf("未注册误判为未命中 %v %v", ok, err)
		}
		if err := other.Delete("语言"); !errors.Is(err, cache.ErrStorageNotFound) {
			t.Fatalf("删除未配置的缓存器 %v", err)
		}
	}
	if v, err := m.Get("语言"); err != nil || v != "中文" {
		t.Fatalf("影响默认缓存 %v %v", v, err)
	}
}

// TestE缓存管理器_SetStorage 无效注册不能覆盖已有后端。
func TestE缓存管理器_SetStorage(t *testing.T) {
	var zero cache.E缓存管理器
	if zero.SetStorage("a", memory.NewMem缓存器()) == nil {
		t.Fatal("未构造的管理器不应报告注册成功")
	}
	m := cache.New缓存管理器("a")
	original := memory.NewMem缓存器()
	if err := m.SetStorage("a", original); err != nil {
		t.Fatal(err)
	}
	if m.SetStorage("", original) == nil || m.SetStorage("a", nil) == nil || m.SetStorage("a", (*memory.Mem缓存器)(nil)) == nil {
		t.Fatal("接受了空名称或空后端")
	}
	if err := m.Set("a", "保留"); err != nil {
		t.Fatal(err)
	}
	if v, err := original.Get("a"); err != nil || v != "保留" {
		t.Fatal(v, err)
	}
}

// TestE缓存管理器_GetStorage 选择器可以提前创建，读取时使用最新注册的后端。
func TestE缓存管理器_GetStorage(t *testing.T) {
	m := cache.New缓存管理器("默认")
	other := m.GetStorage("备用")
	if err := other.SetStorage("默认", memory.NewMem缓存器()); err != nil {
		t.Fatal(err)
	}
	if err := m.Set("k", "默认值"); err != nil {
		t.Fatal(err)
	}
	old := memory.NewMem缓存器()
	if err := m.SetStorage("备用", old); err != nil {
		t.Fatal(err)
	}
	if err := other.Set("k", "旧值"); err != nil {
		t.Fatal(err)
	}
	if err := m.SetStorage("备用", memory.NewMem缓存器()); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Get("k"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("仍在使用旧后端 %v", err)
	}
	if err := other.Set("k", "新值"); err != nil {
		t.Fatal(err)
	}
	if v, err := m.GetStorage("备用").Get("k"); v != "新值" || err != nil {
		t.Fatal(v, err)
	}
	if v, err := old.Get("k"); v != "旧值" || err != nil {
		t.Fatal(v, err)
	}
	if v, err := m.Get("k"); v != "默认值" || err != nil {
		t.Fatal(v, err)
	}
}

// TestE缓存管理器_Set 从磁盘记录核对永久和限时写入。拒绝无效参数时保留原值。
func TestE缓存管理器_Set(t *testing.T) {
	dir := t.TempDir()
	m := cache.New缓存管理器("本地")
	if err := m.SetStorage("本地", file.NewFile缓存器(dir)); err != nil {
		t.Fatal(err)
	}
	for _, ttl := range [][]int64{nil, {60}, {0}} {
		if err := m.Set("k", "保留", ttl...); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "k"))
		if err != nil {
			t.Fatal(err)
		}
		var record struct{ EndTime int64 }
		if err = json.Unmarshal(b, &record); err != nil {
			t.Fatal(err)
		}
		if permanent := len(ttl) == 0 || ttl[0] == 0; (record.EndTime == math.MaxInt64) != permanent || record.EndTime <= 0 {
			t.Fatal(ttl, record.EndTime)
		}
	}
	if m.Set("k", "无效", -1) == nil || m.Set("k", "无效", 1, 2) == nil {
		t.Fatal("接受了无效秒数")
	}
	if v, err := m.Get("k"); v != "保留" || err != nil {
		t.Fatal(v, err)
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
	for name, backend := range map[string]cache.E缓存接口{"内存": memory.NewMem缓存器(), "文件": file.NewFile缓存器(t.TempDir()), "SQLite": db} {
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

// faultStore 用第三方后端可以返回的错误验证管理器的错误分类。
type faultStore struct{ err error }

// Set 返回预设的写入失败。
func (s faultStore) Set(string, any, int64) error { return s.err }

// Get 返回预设的读取失败。
func (s faultStore) Get(string) (any, error) { return nil, s.err }

// Del 返回预设的删除失败。
func (s faultStore) Del(string) error { return s.err }

// TestE缓存管理器_错误分类 只有约定的错误才表示未命中，不能吞掉同名故障或格式错误。
func TestE缓存管理器_错误分类(t *testing.T) {
	m := cache.New缓存管理器("本地")
	fault := errors.New(cache.ErrNotFound.Error())
	if err := m.SetStorage("本地", faultStore{fault}); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists("k"); ok || err != fault {
		t.Fatal(ok, err)
	}
	if err := m.Set("k", "值"); err != fault {
		t.Fatal(err)
	}
	if err := m.Delete("k"); err != fault {
		t.Fatal(err)
	}
	if err := m.SetStorage("本地", faultStore{fmt.Errorf("后端 %w", cache.ErrNotFound)}); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists("k"); ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := m.Delete("k"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := m.SetStorage("本地", file.NewFile缓存器(dir)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"", "{"} {
		if err := os.WriteFile(filepath.Join(dir, "bad"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if ok, err := m.Exists("bad"); ok || err == nil || errors.Is(err, cache.ErrNotFound) {
			t.Fatalf("损坏记录 %q 得到 %v %v", s, ok, err)
		}
	}
	if err := m.Delete("../拒绝"); err == nil {
		t.Fatal("无效键被当成未命中")
	}
}

// TestE缓存管理器_并发选择 轮换备用缓存时默认键不变，每次读取均对应一个完整后端。
func TestE缓存管理器_并发选择(t *testing.T) {
	m := cache.New缓存管理器("a")
	stores := []*memory.Mem缓存器{memory.NewMem缓存器(), memory.NewMem缓存器(), memory.NewMem缓存器()}
	for i, store := range stores {
		if err := store.Set("k", i, 3600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.SetStorage("a", stores[0]); err != nil {
		t.Fatal(err)
	}
	if err := m.SetStorage("b", stores[1]); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if n%2 == 0 {
					if err := m.SetStorage("b", stores[j%2+1]); err != nil {
						t.Error(err)
						return
					}
				}
				if v, err := m.GetStorage("b").Get("k"); err != nil || v != 1 && v != 2 {
					t.Error("备用", v, err)
					return
				}
				if v, err := m.Get("k"); err != nil || v != 0 {
					t.Error("默认", v, err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
