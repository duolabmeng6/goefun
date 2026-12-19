package memory

import (
	"strings"
	"testing"
)

// Test缓存后端 验证未命中、覆盖、独立键、删除和过期结果。
func Test缓存后端(t *testing.T) {
	cache := NewMem缓存器()
	if v, err := cache.Get("missing"); err == nil || v != nil {
		t.Fatalf("缺失键得到 %v，错误 %v", v, err)
	}
	if err := cache.Set("fruit", "梨", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := cache.Get("fruit"); err != nil || v != "梨" {
		t.Fatalf("命中 %v，错误 %v", v, err)
	}
	if err := cache.Set("jinzhu", "不相关", 60); err != nil {
		t.Fatal(err)
	}
	if err := cache.Set("fruit", "李", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := cache.Get("fruit"); err != nil || v != "李" {
		t.Fatalf("覆盖 %v %v", v, err)
	}
	if v, err := cache.Get("jinzhu"); err != nil || v != "不相关" {
		t.Fatalf("独立键 %v %v", v, err)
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
}
