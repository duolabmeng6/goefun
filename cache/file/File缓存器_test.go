package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test缓存后端 验证未命中、覆盖、独立键、删除和过期结果。
func Test缓存后端(t *testing.T) {
	cache := NewFile缓存器(t.TempDir())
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
	if _, err := cache.Get("fruit"); err == nil {
		t.Error("删除后仍然命中")
	}
	testcheck.NoError(t, cache.Set("expired", true, -10))
	if value, err := cache.Get("expired"); err == nil || !strings.Contains(err.Error(), "过期") || value != nil {
		t.Fatalf("过期返回 %v，错误 %v", value, err)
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
	testcheck.NoError(t, first.Set("n", 42, 30))
	second := NewFile缓存器(prefix)
	if got, err := second.Get("n"); err != nil || got != float64(42) {
		t.Fatalf("数字 %v，错误 %v", got, err)
	}
	testcheck.NoError(t, os.WriteFile(filepath.Join(dir, "n"), []byte("{"), 0600))
	if _, err := second.Get("n"); err == nil {
		t.Fatal("损坏文件应返回错误")
	}
}

// Test缓存目录 验证不需要尾部分隔符，禁止跨目录键与非普通文件。
func Test缓存目录(t *testing.T) {
	root := t.TempDir()
	c := NewFile缓存器(filepath.Join(root, "data"))
	testcheck.NoError(t, c.Set("样例", true, 60))
	testcheck.NoError(t, os.Mkdir(filepath.Join(root, "data", "dir"), 0700))
	for _, key := range []string{"", ".", "..", "a/b", "a\\b", "../other", "dir", filepath.Join(root, "other")} {
		if err := c.Set(key, 1, 60); err == nil {
			t.Errorf("允许写入 %q", key)
		}
		if _, err := c.Get(key); err == nil {
			t.Errorf("允许读取 %q", key)
		}
		if err := c.Del(key); err == nil {
			t.Errorf("允许移除 %q", key)
		}
	}
	if err := os.Symlink(filepath.Join(root, "其他文件"), filepath.Join(root, "data", "link")); err == nil {
		if err := c.Set("link", true, 60); err == nil {
			t.Fatal("不应写入符号链接")
		}
	}
}

// TestFile缓存器_IsMiss 区分缺失、过期和无效路径。
func TestFile缓存器_IsMiss(t *testing.T) {
	c := NewFile缓存器(t.TempDir())
	testcheck.NoError(t, c.Set("旧", "值", -1))
	for key, want := range map[string]bool{"旧": true, "缺少": true, "../拒绝": false} {
		_, err := c.Get(key)
		if err == nil || c.IsMiss(err) != want {
			t.Fatal(key, err)
		}
	}
	testcheck.Requiref(t, !c.IsMiss(nil), "成功不应判为缺失")
}
