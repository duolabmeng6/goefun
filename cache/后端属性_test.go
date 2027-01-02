package cache_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cache"
	filecache "github.com/duolabmeng6/goefun/v2/cache/file"
	"github.com/duolabmeng6/goefun/v2/cache/memory"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test文件缓存边界属性 非法键不能访问目录外，损坏的记录不能冒充一次成功读取。
func Test文件缓存边界属性(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "缓存")
	guard := filepath.Join(dir, "保留")
	want := []byte("原内容")
	testcheck.NoError(t, os.WriteFile(guard, want, 0600))
	store := filecache.NewFile缓存器(root)
	testcheck.NoError(t, store.Set("a", "有效", 60))
	for _, bad := range []string{"", ".", "..", "../保留", `..\保留`, "a/b", "C:保留", guard} {
		testcheck.Requiref(t, store.Set(bad, "覆盖", 60) != nil && store.Del(bad) != nil, "允许非法键 %q", bad)
		testcheck.Requiref(t, testcheck.ErrOf(store.Get(bad)) != nil, "读取非法键 %q", bad)
	}
	got, err := os.ReadFile(guard)
	testcheck.Requiref(t, err == nil && bytes.Equal(got, want), "目录外文件损坏 %q %v", got, err)
	path := filepath.Join(root, "a")
	record, err := os.ReadFile(path)
	testcheck.NoError(t, err)
	for i := 0; i < len(record); i++ {
		testcheck.NoError(t, os.WriteFile(path, record[:i], 0600))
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
			testcheck.NoError(t, c.E设置值("值", value, 60))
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

// Test旧单精度 读取已落盘的订单，保留普通返回类型，损坏和过期时仍返回零。
func Test旧单精度(t *testing.T) {
	dir := t.TempDir()
	store := filecache.NewFile缓存器(dir)
	c := cache.New缓存类(store)
	key := "取件单"
	for _, id := range []int64{1<<53 + 1, -(1 << 53) - 1, 1<<63 - 1, -1 << 63, -1<<63 + 1, 2138416562611531777} {
		testcheck.NoError(t, c.Set(key, id, 3600))
		next := cache.New缓存类(filecache.NewFile缓存器(dir))
		if next.GetInt(key) != id || next.Get(key) != float64(id) || next.GetFloat(key) != float64(id) {
			t.Fatalf("重开后 %d 得到 %v 和 %v", id, next.GetInt(key), next.Get(key))
		}
	}
	for _, s := range []string{`{"DataType":"int64","Data":9007199254740993,"EndTime":1}`, `{"DataType":"int64","Data":9007199254740993,"EndTime":9223372036854775807}[]`} {
		testcheck.NoError(t, os.WriteFile(filepath.Join(dir, key), []byte(s), 0600))
		testcheck.Equal(t, c.GetInt(key), 0)
	}
}

// 限额缓存 即使包装内置文件缓存，也必须按业务自己的 Get 读取。
type 限额缓存 struct{ *filecache.File缓存器 }

// Get 只允许读取一项限额。
func (限额缓存) Get(string) (any, error) { return int64(17), nil }

// Test业务读取优先 包装后不能绕过替换的 Get，也不能因新增字段破坏同一后端的可比性。
func Test业务读取优先(t *testing.T) {
	store := filecache.NewFile缓存器(t.TempDir())
	c := cache.New缓存类(store)
	testcheck.NoError(t, c.Set("限额", int64(1000), 60))
	testcheck.Equal(t, cache.New缓存类(限额缓存{store}).GetInt("限额"), 17)
	testcheck.Equal(t, *c, *cache.New缓存类(store))
}
