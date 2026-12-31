package memory

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test缓存后端 验证未命中、覆盖、独立键、删除和过期结果。
func Test缓存后端(t *testing.T) {
	cache := NewMem缓存器()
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
