package datetime_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/datetime"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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
		testcheck.Equalf(t, datetime.E到时间从时间戳(v).E取时间戳(), 1700000000, "时间戳 %d", v)
	}
	testcheck.Checkf(t, datetime.E到时间从时间戳(0).Time.IsZero(), "时间戳 0 应得到零值时间")
}

// TestE日期时间型_E取星期几 核对平年二月周日零点的星期几。
func TestE日期时间型_E取星期几(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取星期几(), 7)
}

// TestE日期时间型_E取月天数 核对平年二月周日零点的月天数。
func TestE日期时间型_E取月天数(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取月天数(), 28)
}

// TestE日期时间型_E取年份 核对平年二月周日零点的年份。
func TestE日期时间型_E取年份(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取年份(), 2023)
}

// TestE日期时间型_E取月份 核对平年二月周日零点的月份。
func TestE日期时间型_E取月份(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取月份(), 2)
}

// TestE日期时间型_E取日 核对平年二月周日零点的日。
func TestE日期时间型_E取日(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取日(), 5)
}

// TestE日期时间型_E取小时 核对平年二月周日零点的小时。
func TestE日期时间型_E取小时(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取小时(), 0)
}

// TestE日期时间型_E取分钟 核对平年二月周日零点的分钟。
func TestE日期时间型_E取分钟(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取分钟(), 0)
}

// TestE日期时间型_E取秒 核对平年二月周日零点的秒。
func TestE日期时间型_E取秒(t *testing.T) {
	d := datetime.E到时间("2023-02-05 00:00:00")
	testcheck.Equal(t, d.E取秒(), 0)
}

// TestE日期时间型_E取毫秒 核对高精度时间戳中的毫秒分量。
func TestE日期时间型_E取毫秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	testcheck.Equal(t, d.E取毫秒(), 987)
}

// TestE日期时间型_E取微秒 核对高精度时间戳中的微秒分量。
func TestE日期时间型_E取微秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	testcheck.Equal(t, d.E取微秒(), 987654)
}

// TestE日期时间型_E取纳秒 核对高精度时间戳中的纳秒分量。
func TestE日期时间型_E取纳秒(t *testing.T) {
	d := datetime.E到时间从时间戳(1600000000987654321)
	testcheck.Equal(t, d.E取纳秒(), 987654321)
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
	testcheck.Equal(t, d.E时间到文本(""), "2024-02-29 15:04:05")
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
	testcheck.Equal(t, d.E大于(datetime.E到时间("2024-02-29 15:04:05")), false)
}

// TestE日期时间型_E小于 检查相同时刻的比较结果。
func TestE日期时间型_E小于(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	testcheck.Equal(t, d.E小于(datetime.E到时间("2024-02-29 15:04:05")), false)
}

// TestE日期时间型_E等于 检查相同时刻的比较结果。
func TestE日期时间型_E等于(t *testing.T) {
	d := datetime.E到时间("2024-02-29 15:04:05")
	testcheck.Equal(t, d.E等于(datetime.E到时间("2024-02-29 15:04:05")), true)
}

// TestE日期时间型_E到友好时间 区分过去、未来及一年以上的时间。
func TestE日期时间型_E到友好时间(t *testing.T) {
	for _, tc := range []struct {
		days int
		want string
	}{{-2, "2 天前"}, {-800, "很久以前"}, {800, "很久以后"}} {
		d := datetime.E到时间从时间戳(time.Now().Add(time.Duration(tc.days) * 24 * time.Hour).Unix())
		testcheck.Equalf(t, d.E到友好时间(), tc.want, "偏移 %d 天", tc.days)
	}
}

// Fuzz登记时间 用原先的十三种格式逐个尝试，对照解析结果、纳秒、时区和无效输入。
func Fuzz登记时间(f *testing.F) {
	formats := []string{
		time.RFC3339Nano, "2006-1-2 15:04:05 -0700 MST", "2006-1-2 15:04:05 -0700",
		"2006-1-2 15:04:05", "2006-1-2 15:04", "2006-1-2",
		"2006/1/2 15:04:05", "2006/1/2 15:04", "2006/1/2",
		"2006年1月2日 15:04:05", "2006年1月2日", "20060102150405", "20060102",
	}
	stamp := time.Date(2024, 2, 29, 6, 7, 8, 901000000, time.FixedZone("NPT", 5*3600+45*60))
	for _, layout := range formats {
		f.Add(stamp.Format(layout))
	}
	for _, s := range []string{"", "20230101", "20260229", "2024-02-29T6:07:08,9Z", "20260101000000,1",
		" 2024-2-9   6:07:08.1   -0230   NST ", "2024年1月9日 1:01:02", "2024/1/9  1:01", "0000-1-1", "00000102", "2024年12月31日", "2024/1/9 03:01:08 +0000"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 8192 {
			return
		}
		got := datetime.E到时间(s)
		if got == nil {
			t.Fatalf("%q 未返回日期对象", s)
		}
		for _, layout := range formats {
			want, err := time.ParseInLocation(layout, strings.TrimSpace(s), time.Local)
			if err != nil {
				continue
			}
			if got.Time == nil || !got.Time.Equal(want) || got.Time.Location().String() != want.Location().String() || got.Time.Format("MST -0700") != want.Format("MST -0700") {
				t.Fatalf("%q 按 %s 得到 %v，期望 %v", s, layout, got.Time, want)
			}
			return
		}
		if got.Time != nil {
			t.Fatalf("无效输入 %q 被识别为 %v", s, got.Time)
		}
	})
}
