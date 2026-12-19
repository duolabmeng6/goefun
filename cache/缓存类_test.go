package cache_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v3/cache"
	"github.com/duolabmeng6/goefun/v3/cache/memory"
)

// TestNew缓存类 封装层能读到底层已有的值。
func TestNew缓存类(t *testing.T) {
	backend := memory.NewMem缓存器()
	if err := backend.Set("lang", "zh", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.New缓存类(backend).GetString("lang"); got != "zh" {
		t.Errorf("得到 %v，期望 %v", got, "zh")
	}
}

// TestE缓存类_Set 检查后端实际保存和删除的状态。
func TestE缓存类_Set(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetString("lang"); got != "zh" {
		t.Errorf("得到 %v，期望 %v", got, "zh")
	}
}

// TestE缓存类_E设置值 检查后端实际保存和删除的状态。
func TestE缓存类_E设置值(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.E设置值("lang", "zh", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetString("lang"); got != "zh" {
		t.Errorf("得到 %v，期望 %v", got, "zh")
	}
}

// TestE缓存类_Del 检查后端实际保存和删除的状态。
func TestE缓存类_Del(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		t.Fatal(err)
	}
	if err := cache.Del("lang"); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetString("lang"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE缓存类_E删除 检查后端实际保存和删除的状态。
func TestE缓存类_E删除(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if err := cache.Set("lang", "zh", 60); err != nil {
		t.Fatal(err)
	}
	if err := cache.E删除("lang"); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetString("lang"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE缓存类_Get 核对命中结果与缺失键的默认值。
func TestE缓存类_Get(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.Get("missing"); got != nil {
		t.Fatalf("缺失键返回 %v", got)
	}
	if err := cache.Set("item", 42, 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.Get("item"); got != 42 {
		t.Errorf("得到 %v，期望 %v", got, 42)
	}
}

// TestE缓存类_E取值 核对命中结果与缺失键的默认值。
func TestE缓存类_E取值(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.E取值("missing"); got != nil {
		t.Fatalf("缺失键返回 %v", got)
	}
	if err := cache.Set("item", "桃", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.E取值("item"); got != "桃" {
		t.Errorf("得到 %v，期望 %v", got, "桃")
	}
}

// TestE缓存类_GetString 核对命中结果与缺失键的默认值。
func TestE缓存类_GetString(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.GetString("missing"); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	if err := cache.Set("item", "茶", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetString("item"); got != "茶" {
		t.Errorf("得到 %v，期望 %v", got, "茶")
	}
}

// TestE缓存类_GetInt 核对命中结果与缺失键的默认值。
func TestE缓存类_GetInt(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.GetInt("missing"); got != int64(0) {
		t.Errorf("得到 %v，期望 %v", got, int64(0))
	}
	if err := cache.Set("item", "12", 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetInt("item"); got != int64(12) {
		t.Errorf("得到 %v，期望 %v", got, int64(12))
	}
}

// TestE缓存类_GetFloat 核对命中结果与缺失键的默认值。
func TestE缓存类_GetFloat(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.GetFloat("missing"); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
	if err := cache.Set("item", 1.25, 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetFloat("item"); got != 1.25 {
		t.Errorf("得到 %v，期望 %v", got, 1.25)
	}
}

// TestE缓存类_GetBool 核对命中结果与缺失键的默认值。
func TestE缓存类_GetBool(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.GetBool("missing"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
	if err := cache.Set("item", true, 60); err != nil {
		t.Fatal(err)
	}
	if got := cache.GetBool("item"); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE缓存类_GetBytes 核对命中结果与缺失键的默认值。
func TestE缓存类_GetBytes(t *testing.T) {
	cache := cache.New缓存类(memory.NewMem缓存器())
	if got := cache.GetBytes("missing"); got != nil {
		t.Fatalf("缺失键返回 %v", got)
	}
	if err := cache.Set("item", "R28=", 60); err != nil {
		t.Fatal(err)
	}
	if got := string(cache.GetBytes("item")); got != "Go" {
		t.Errorf("得到 %v，期望 %v", got, "Go")
	}
	if err := cache.Set("item", "%", 60); err != nil {
		t.Fatal(err)
	}
	if cache.GetBytes("item") != nil {
		t.Fatal("损坏的 Base64 应返回 nil")
	}
}

// Test类型不匹配 验证未命中和类型不同都使用默认值，字节集读出后可以独立修改。
func Test类型不匹配(t *testing.T) {
	c := cache.New缓存类(memory.NewMem缓存器())
	data := []byte("Go")
	if err := c.Set("x", data, 60); err != nil {
		t.Fatal(err)
	}
	if c.GetString("x") != "" || c.GetFloat("x") != 0 || c.GetBool("x") {
		t.Fatal("错误类型返回了有效值")
	}
	got := c.GetBytes("x")
	if string(got) != "Go" {
		t.Fatalf("读到 %q", got)
	}
	got[0] = 'g'
	if string(data) != "Go" {
		t.Fatal("读取结果修改了原值")
	}
	if err := c.Set("x", 42, 60); err != nil || c.GetBytes("x") != nil {
		t.Fatal("非字节值应返回 nil")
	}
}
