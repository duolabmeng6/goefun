package core_test

import (
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/core"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNew日期时间型 用调用前后的时间界定结果。
func TestNew日期时间型(t *testing.T) {
	before := time.Now()
	got := core.New日期时间型()
	if got.Time == nil || got.Time.Before(before) || got.Time.After(time.Now()) {
		t.Fatalf("时间不在调用区间内 %v", got.Time)
	}
}

// TestE取现行时间 用调用前后的时间界定结果。
func TestE取现行时间(t *testing.T) {
	before := time.Now()
	got := core.E取现行时间()
	if got.Time == nil || got.Time.Before(before) || got.Time.After(time.Now()) {
		t.Fatalf("时间不在调用区间内 %v", got.Time)
	}
}

// TestE取时间戳 确认单位为 Unix 秒。
func TestE取时间戳(t *testing.T) {
	before := time.Now().Unix()
	if got := core.E取时间戳(); got < before || got > time.Now().Unix() {
		t.Fatalf("时间戳 %d 不在当前秒数范围内", got)
	}
}

// TestE到时间 确认解析失败时返回对象中的时间字段为空。
func TestE到时间(t *testing.T) {
	if d := core.E到时间("无效日期"); d == nil || d.Time != nil {
		t.Fatalf("无效输入得到 %#v", d)
	}
}

// TestE到时间从时间戳 检查秒、毫秒和零值的解析。
func TestE到时间从时间戳(t *testing.T) {
	for _, v := range []int64{1700000000, 1700000000000} {
		if got := core.E到时间从时间戳(v).E取时间戳(); got != 1700000000 {
			t.Errorf("时间戳 %d 得到 %d 秒", v, got)
		}
	}
	testcheck.Checkf(t, core.E到时间从时间戳(0).Time.IsZero(), "时间戳 0 应得到零值时间")
}
