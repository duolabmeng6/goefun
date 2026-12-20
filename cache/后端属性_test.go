package cache_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v3/cache"
	filecache "github.com/duolabmeng6/goefun/v3/cache/file"
	"github.com/duolabmeng6/goefun/v3/cache/memory"
)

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
