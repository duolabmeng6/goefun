package memory

import (
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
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

// Test原值和空键 只有键不存在时才报告未命中，取出切片后仍能修改原值。
func Test原值和空键(t *testing.T) {
	var c Mem缓存器
	testcheck.NoError(t, c.Set("", nil, 60))
	testcheck.Result(c.Get("")).Require(t, nil, "已存入的 nil")
	a := []byte("abc")
	testcheck.NoError(t, c.Set("", a, math.MaxInt64))
	testcheck.Result(c.Get("")).Must(t).([]byte)[0] = 'z'
	testcheck.Equal(t, string(a), "zbc")
	testcheck.NoError(t, c.Set("", nil, math.MinInt64))
	testcheck.RequireErrorIs(t, testcheck.ErrOf(c.Get("")), cachedata.ErrExpired)
	testcheck.RequireErrorIs(t, testcheck.ErrOf(c.Get("")), cachedata.ErrNotFound)
}

// Test到期与续存 即便同时读到旧记录过期，清理也不能误删新记录。
func Test到期与续存(t *testing.T) {
	var c Mem缓存器
	for range 50 {
		testcheck.NoError(t, c.Set("预约", 0, -1))
		var group sync.WaitGroup
		start := make(chan struct{})
		for range 8 {
			group.Go(func() {
				<-start
				v, err := c.Get("预约")
				if err != cachedata.ErrExpired && err != cachedata.ErrNotFound && (err != nil || v != 1) {
					t.Errorf("到期或续存时读取 %v, %v", v, err)
				}
			})
		}
		close(start)
		testcheck.NoError(t, c.Set("预约", 1, 60))
		group.Wait()
		testcheck.Result(c.Get("预约")).Require(t, 1, "续存")
	}
}
