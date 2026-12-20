package datetime_test

import (
	"math"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/datetime"
)

// TestNew日期时间型 用调用前后的时间界定结果。
func TestNew日期时间型(t *testing.T) {
	before := time.Now()
	got := datetime.New日期时间型()
	if got.Time == nil || got.Time.Before(before) || got.Time.After(time.Now()) {
		t.Fatalf("时间不在调用区间内 %v", got.Time)
	}
}

// TestE取现行时间 用调用前后的时间界定结果。
func TestE取现行时间(t *testing.T) {
	before := time.Now()
	got := datetime.E取现行时间()
	if got.Time == nil || got.Time.Before(before) || got.Time.After(time.Now()) {
		t.Fatalf("时间不在调用区间内 %v", got.Time)
	}
}

// TestE取时间戳 确认单位为 Unix 秒。
func TestE取时间戳(t *testing.T) {
	before := time.Now().Unix()
	if got := datetime.E取时间戳(); got < before || got > time.Now().Unix() {
		t.Fatalf("时间戳 %d 不在当前秒数范围内", got)
	}
}

// TestE到时间 确认解析失败时返回对象中的时间字段为空。
func TestE到时间(t *testing.T) {
	if d := datetime.E到时间("无效日期"); d == nil || d.Time != nil {
		t.Fatalf("无效输入得到 %#v", d)
	}
}

// TestE到时间从时间戳 检查秒、毫秒和零值的解析。
func TestE到时间从时间戳(t *testing.T) {
	for _, v := range []int64{1700000000, 1700000000000} {
		if got := datetime.E到时间从时间戳(v).E取时间戳(); got != 1700000000 {
			t.Errorf("时间戳 %d 得到 %d 秒", v, got)
		}
	}
	if !datetime.E到时间从时间戳(0).Time.IsZero() {
		t.Error("时间戳 0 应得到零值时间")
	}
}

// TestE日期时间型_E取星期几 核对平年二月周日零点的星期几。
func TestE日期时间型_E取星期几(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取星期几(); got != 7 {
		t.Errorf("得到 %v，期望 %v", got, 7)
	}
}

// TestE日期时间型_E取月天数 核对平年二月周日零点的月天数。
func TestE日期时间型_E取月天数(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取月天数(); got != 28 {
		t.Errorf("得到 %v，期望 %v", got, 28)
	}
}

// TestE日期时间型_E取年份 核对平年二月周日零点的年份。
func TestE日期时间型_E取年份(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取年份(); got != 2023 {
		t.Errorf("得到 %v，期望 %v", got, 2023)
	}
}

// TestE日期时间型_E取月份 核对平年二月周日零点的月份。
func TestE日期时间型_E取月份(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取月份(); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
}

// TestE日期时间型_E取日 核对平年二月周日零点的日。
func TestE日期时间型_E取日(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取日(); got != 5 {
		t.Errorf("得到 %v，期望 %v", got, 5)
	}
}

// TestE日期时间型_E取小时 核对平年二月周日零点的小时。
func TestE日期时间型_E取小时(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取小时(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE日期时间型_E取分钟 核对平年二月周日零点的分钟。
func TestE日期时间型_E取分钟(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取分钟(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE日期时间型_E取秒 核对平年二月周日零点的秒。
func TestE日期时间型_E取秒(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	if got := d.E取秒(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestE日期时间型_E取毫秒 核对高精度时间戳中的毫秒分量。
func TestE日期时间型_E取毫秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	if got := d.E取毫秒(); got != 987 {
		t.Errorf("得到 %v，期望 %v", got, 987)
	}
}

// TestE日期时间型_E取微秒 核对高精度时间戳中的微秒分量。
func TestE日期时间型_E取微秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	if got := d.E取微秒(); got != 987654 {
		t.Errorf("得到 %v，期望 %v", got, 987654)
	}
}

// TestE日期时间型_E取纳秒 核对高精度时间戳中的纳秒分量。
func TestE日期时间型_E取纳秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	if got := d.E取纳秒(); got != 987654321 {
		t.Errorf("得到 %v，期望 %v", got, 987654321)
	}
}

// TestE日期时间型_E取时间戳 核对正负时间戳在单位切换处的往返结果和跨单位换算。
func TestE日期时间型_E取时间戳(t *testing.T) {
	for _, tc := range []struct {
		unit   time.Duration
		stamps []int64
	}{
		{time.Second, []int64{-1e10 + 1, -1, 1, 1e10 - 1}},
		{time.Millisecond, []int64{-1e13 + 1, -1e10 - 1, -1e10, 1e10, 1e10 + 1, 1e13 - 1}},
		{time.Microsecond, []int64{-1e16 + 1, -1e13 - 1, -1e13, 1e13, 1e13 + 1, 1e16 - 1}},
		{time.Nanosecond, []int64{math.MinInt64, -1e16 - 1, -1e16, 1e16, 1e16 + 1, 1600000000987654321, math.MaxInt64}},
	} {
		perSecond := int64(time.Second / tc.unit)
		for _, stamp := range tc.stamps {
			// 先拆出整秒，避免把整个时间戳换算为纳秒时溢出。
			want := time.Unix(stamp/perSecond, stamp%perSecond*int64(tc.unit))
			d := datetime.E到时间从时间戳(stamp)
			if d.Time == nil || !d.Time.Equal(want) {
				t.Fatalf("时间戳 %d 得到 %v，期望 %v", stamp, d.Time, want)
			}
			check := func(unit time.Duration, got, expected int64) {
				if unit == tc.unit {
					expected = stamp
				}
				if got != expected {
					t.Errorf("时间戳 %d 按 %v 读取为 %d，期望 %d", stamp, unit, got, expected)
				}
			}
			check(time.Second, d.E取时间戳(), want.Unix())
			check(time.Millisecond, d.E取时间戳毫秒(), want.UnixMilli())
			check(time.Microsecond, d.E取时间戳微秒(), want.UnixMicro())
			if stamp >= math.MinInt64/int64(tc.unit) && stamp <= math.MaxInt64/int64(tc.unit) {
				check(time.Nanosecond, d.E取时间戳纳秒(), want.UnixNano())
			}
		}
	}
}

// TestE日期时间型_E时间到文本 验证空格式包含时分秒。
func TestE日期时间型_E时间到文本(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	if got := d.E时间到文本(""); got != "2024-02-29 15:04:05" {
		t.Errorf("得到 %v，期望 %v", got, "2024-02-29 15:04:05")
	}
}

// TestE日期时间型_E增减日期 检查跨年减一天和接收者更新。
func TestE日期时间型_E增减日期(t *testing.T) {
	d := datetime.E到时间("2024-01-01")
	if got := d.E增减日期(0, 0, -1); got != d || d.E时间到文本("Y-m-d") != "2023-12-31" {
		t.Fatalf("跨年结果 %v", got.Time)
	}
}

// TestE日期时间型_E增减时间 检查跨小时的正负增量会更新接收者。
func TestE日期时间型_E增减时间(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	before := d.E取时间戳()
	if got := d.E增减时间(1, -1, 3); got != d || got.E取时间戳() != before+3543 {
		t.Fatalf("时间增量错误 %v", got.Time)
	}
}

// TestE日期时间型_E大于 检查相同时刻的比较结果。
func TestE日期时间型_E大于(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	if got := d.E大于(datetime.E到时间("2024-02-29 15:04:05")); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestE日期时间型_E小于 检查相同时刻的比较结果。
func TestE日期时间型_E小于(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	if got := d.E小于(datetime.E到时间("2024-02-29 15:04:05")); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestE日期时间型_E等于 检查相同时刻的比较结果。
func TestE日期时间型_E等于(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	if got := d.E等于(datetime.E到时间("2024-02-29 15:04:05")); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
}

// TestE日期时间型_E到友好时间 区分过去、未来及一年以上的时间。
func TestE日期时间型_E到友好时间(t *testing.T) {
	for _, tc := range []struct {
		days int
		want string
	}{{-2, "2 天前"}, {-800, "很久以前"}, {800, "很久以后"}} {
		d := datetime.E到时间从时间戳(time.Now().Add(time.Duration(tc.days) * 24 * time.Hour).Unix())
		if got := d.E到友好时间(); got != tc.want {
			t.Errorf("偏移 %d 天得到 %q，期望 %q", tc.days, got, tc.want)
		}
	}
}
