package datetime_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/datetime"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestCalendarFormatting 验证中英文日期、毫秒、星期、闰年和带时区输入。
func TestCalendarFormatting(t *testing.T) {
	d := datetime.E到时间("2024-02-29T23:59:59.007+08:00")
	testcheck.Requiref(t, d.Time != nil, "无法解析带时区日期")
	if got := d.E时间到文本(`Y年n月j日 H:i:s.u N w W z t P \Y`); got != "2024年2月29日 23:59:59.007 4 4 09 59 29 +08:00 Y" {
		t.Fatalf("日期标记错误 %q", got)
	}
	if got := d.E增减时间(0, 0, 2).E时间到文本(""); got != "2024-03-01 00:00:01" {
		t.Fatalf("跨月结果 %q", got)
	}
	for _, input := range []string{"2024年2月29日", "2024/2/29", "20240229", "2024-02-29 00:00"} {
		if v := datetime.E到时间(input); v.Time == nil || v.Time.Day() != 29 || v.Time.Location() != time.Local {
			t.Fatalf("日期 %s 得到 %v", input, v)
		}
	}
	if d := datetime.E到时间("2023-02-29"); d.Time != nil {
		t.Fatal("非闰年二月没有 29 日")
	}
}

// TestTimestampUnits 验证负时间戳、微秒及纳秒保持正确精度。
func TestTimestampUnits(t *testing.T) {
	for _, n := range []int64{-1700000000, -1700000000000, -1700000000000000, -1700000000000000000} {
		if got := datetime.E到时间从时间戳(n).E取时间戳(); got != -1700000000 {
			t.Errorf("时间戳 %d 得到 %d", n, got)
		}
	}
}

// Test日期标记属性 对照逐字段输出，覆盖跨年周数、毫秒补零、转义与缓冲区扩容。
func Test日期标记属性(t *testing.T) {
	prefix := strings.Repeat("日期", 12)
	for _, year := range []int{-1, 0, 99, 2020, 2021, 9999, 10000} {
		for ms := 0; ms < 1000; ms++ {
			stamp := time.Date(year, 1, ms%367-2, ms%24, ms%60, ms%60, ms*1e6+999999, time.UTC)
			d := datetime.E日期时间型{Time: &stamp}
			date := fmt.Sprintf("%s-%s-%s", stamp.Format("2006"), stamp.Format("01"), stamp.Format("02"))
			clock := fmt.Sprintf("%02d:%02d:%02d", stamp.Hour(), stamp.Minute(), stamp.Second())
			_, week := stamp.ISOWeek()
			for layout, want := range map[string]string{
				"": date + " " + clock, "Y-m-d H:i:s": date + " " + clock, "Y-m-d": date, "H:i:s": clock,
				prefix + "\\u u W\\": fmt.Sprintf("%su %03d %02d\\", prefix, ms, week),
			} {
				if got := d.E时间到文本(layout); got != want {
					t.Fatalf("%v %q 得到 %q，期望 %q", stamp, layout, got, want)
				}
			}
		}
	}
}
