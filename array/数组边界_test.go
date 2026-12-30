package array_test

import (
	"reflect"
	"sync"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestStableDedup 多个相邻重复项只留一份，启用锁的副本和分组也不应泄露内部切片。
func TestStableDedup(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "甲", "甲", "乙", "甲", "乙", "丙"}, true)
	if got := a.Unique().Join(""); got != "甲乙丙" {
		t.Fatalf("去重得到 %q", got)
	}
	clone := a.Clone()
	clone.Slice()[0] = "改"
	clone.Chunk(2)[0][1] = "改"
	testcheck.Requiref(t, clone.Join("") == "甲乙丙", "克隆后应保留内部锁和切片保护")
	testcheck.Requiref(t, len(clone.Rands(0)) == 0 && len(clone.PopRands(-1)) == 0 && clone.Len() == 3, "非正数量不应消耗元素")
	if err := a.UnmarshalValue([]int{1, 2, 3}); err != nil || !reflect.DeepEqual(a.Slice(), []string{"1", "2", "3"}) {
		t.Fatalf("切片转换 %v，错误 %v", a, err)
	}
}

// TestConcurrentArray 检查并发查找、随机移除、迭代副本与追加不会破坏内部状态。
func TestConcurrentArray(t *testing.T) {
	a := array.New文本型数组()
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 120; j++ {
				a.E加入成员("x")
				a.Contains("x")
				a.Clone().Shuffle()
				a.PopRand()
				a.RemoveValue("x")
			}
		}()
	}
	wg.Wait()
	testcheck.Requiref(t, a.Len() == 0 && a.Rand() == "" && a.PopRand() == "", "并发操作后应为空数组")
}
