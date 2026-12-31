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
	testcheck.Result(cache.Get("fruit")).Require(t, "梨", "命中")
	testcheck.NoError(t, cache.Set("jinzhu", "不相关", 60))
	testcheck.NoError(t, cache.Set("fruit", "李", 60))
	testcheck.Result(cache.Get("fruit")).Require(t, "李", "覆盖")
	testcheck.Result(cache.Get("jinzhu")).Require(t, "不相关", "独立键")
	testcheck.NoError(t, cache.Del("fruit"))
	testcheck.Checkf(t, testcheck.ErrOf(cache.Get("fruit")) != nil, "删除后仍然命中")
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
	testcheck.Checkf(t, first.Set("bad", make(chan int), 30) != nil, "通道无法序列化")
	testcheck.NoError(t, first.Set("n", 42, 30))
	second := NewFile缓存器(prefix)
	testcheck.Result(second.Get("n")).Require(t, float64(42), "数字")
	testcheck.NoError(t, os.WriteFile(filepath.Join(dir, "n"), []byte("{"), 0600))
	testcheck.Requiref(t, testcheck.ErrOf(second.Get("n")) != nil, "损坏文件应返回错误")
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
		testcheck.Requiref(t, c.Set("link", true, 60) != nil, "不应写入符号链接")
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

// 同步状态 模拟在编码期间写回较长的上一次同步内容。
type 同步状态 string

// MarshalJSON 改变文件长度后返回本次要存的状态。
func (p 同步状态) MarshalJSON() ([]byte, error) {
	return []byte("{\"状态\":\"已取\"}"), os.WriteFile(string(p), []byte(strings.Repeat("旧备注", 128)), 0600)
}

// Test覆盖后没有旧尾部 先增大再缩短同一条记录，原文件、权限和最终状态都应保留。
func Test覆盖后没有旧尾部(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "取件")
	c := NewFile缓存器(dir)
	path := filepath.Join(dir, "386")
	testcheck.NoError(t, c.Set("386", "预约", 60))
	before := testcheck.Result(os.Stat(path)).Must(t)
	large := strings.Repeat("开票", 3000)
	for _, step := range []struct{ in, want any }{{large, large}, {"", ""}, {同步状态(path), map[string]any{"状态": "已取"}}} {
		testcheck.NoError(t, c.Set("386", step.in, 60))
		testcheck.Result(c.Get("386")).Require(t, step.want, "改写后读回")
	}
	after := testcheck.Result(os.Stat(path)).Must(t)
	testcheck.Requiref(t, os.SameFile(before, after) && before.Mode() == after.Mode(), "覆盖后文件或权限发生变化")
}
