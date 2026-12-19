package cache_test

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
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

// Test文件缓存边界属性 非法键不能访问目录外，损坏的记录不能冒充一次成功读取。
func Test文件缓存边界属性(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "缓存")
	guard := filepath.Join(dir, "保留")
	want := []byte("原内容")
	if err := os.WriteFile(guard, want, 0600); err != nil {
		t.Fatal(err)
	}
	store := filecache.NewFile缓存器(root)
	if err := store.Set("a", "有效", 60); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", ".", "..", "../保留", `..\保留`, "a/b", "C:保留", guard} {
		if store.Set(bad, "覆盖", 60) == nil || store.Del(bad) == nil {
			t.Fatalf("允许非法键 %q", bad)
		}
		if _, err := store.Get(bad); err == nil {
			t.Fatalf("读取非法键 %q", bad)
		}
	}
	got, err := os.ReadFile(guard)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("目录外文件损坏 %q %v", got, err)
	}
	path := filepath.Join(root, "a")
	record, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(record); i++ {
		if err := os.WriteFile(path, record[:i], 0600); err != nil {
			t.Fatal(err)
		}
		if v, err := store.Get("a"); err == nil || v != nil {
			t.Fatalf("记录前 %d 字节被接受", i)
		}
	}
}

// Test类型读取属性 支持的字节切片和 Base64 均返回独立结果，错误类型使用约定的零值。
func Test类型读取属性(t *testing.T) {
	for _, b := range []cache.E缓存接口{&memory.Mem缓存器{}, filecache.NewFile缓存器(t.TempDir())} {
		c := cache.New缓存类(b)
		for n := 1; n <= 80; n++ {
			value := bytes.Repeat([]byte{byte(n)}, n)
			if err := c.E设置值("值", value, 60); err != nil {
				t.Fatal(err)
			}
			got := c.GetBytes("值")
			if !bytes.Equal(got, value) {
				t.Fatalf("长度 %d 往返失败", n)
			}
			got[0] ^= 0xff
			if !bytes.Equal(c.GetBytes("值"), value) || c.GetBool("值") || c.GetFloat("值") != 0 {
				t.Fatalf("修改副本影响缓存或错误类型未返回零值 %d", n)
			}
		}
	}
}
