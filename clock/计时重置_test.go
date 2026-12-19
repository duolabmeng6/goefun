package clock

import (
	"testing"
	"time"
)

// TestE时间统计类_E开始 用过去的起点验证计时器重置。
func TestE时间统计类_E开始(t *testing.T) {
	timer := E时间统计类{t: time.Unix(1, 0)}
	before := time.Now()
	timer.E开始()
	if timer.t.Before(before) || timer.t.After(time.Now()) {
		t.Fatalf("重置后起点 %v", timer.t)
	}
}
