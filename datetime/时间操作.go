package datetime

import (
	"strconv"
	"strings"
	"time"
)

// 日期操作的设计参考 https://github.com/uniplaces/carbon 。

// E日期时间型 保存日期和时间。调用各方法前须确保 Time 字段非 nil。
type E日期时间型 struct {
	Time *time.Time
}

// New日期时间型 创建记录当前本地时间的日期对象。
func New日期时间型() *E日期时间型 {
	return E取现行时间()
}

// E取星期几 返回 ISO 星期序号，星期一为 1，星期日为 7。
func (d *E日期时间型) E取星期几() int64 {
	return int64((int(d.Time.Weekday())+6)%7 + 1)
}

// E取月天数 按对象所在时区的公历年月返回天数。闰年二月为 29 天，当地跳过月末零点不影响结果。
func (d *E日期时间型) E取月天数() int64 {
	y, m, _ := d.Time.Date()
	if m == time.February && y%4 == 0 && (y%100 != 0 || y%400 == 0) {
		return 29
	}
	return [...]int64{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[m]
}

// E取年份 返回公历年份。
func (d *E日期时间型) E取年份() int64 {
	return int64(d.Time.Year())
}

// E取月份 返回月份序号，范围为 1 到 12。
func (d *E日期时间型) E取月份() int64 {
	return int64(d.Time.Month())
}

// E取日 返回月份中的日期，从 1 开始。
func (d *E日期时间型) E取日() int64 {
	return int64(d.Time.Day())
}

// E取小时 按 24 小时制返回小时数，范围为 0 到 23。
func (d *E日期时间型) E取小时() int64 {
	return int64(d.Time.Hour())
}

// E取分钟 返回当前小时内的分钟数，范围为 0 到 59。
func (d *E日期时间型) E取分钟() int64 {
	return int64(d.Time.Minute())
}

// E取秒 返回当前分钟内的秒数，范围为 0 到 59。
func (d *E日期时间型) E取秒() int64 {
	return int64(d.Time.Second())
}

// E取毫秒 返回当前秒内的毫秒数，范围为 0 到 999。
func (d *E日期时间型) E取毫秒() int64 {
	return int64(d.Time.Nanosecond()) / 1e6
}

// E取微秒 返回当前秒内的微秒数，范围为 0 到 999999。
func (d *E日期时间型) E取微秒() int64 {
	return int64(d.Time.Nanosecond()) / 1e3
}

// E取纳秒 返回当前秒内的纳秒数，范围为 0 到 999999999。
func (d *E日期时间型) E取纳秒() int64 {
	return int64(d.Time.Nanosecond()) / 1
}

// E取时间戳 返回从 Unix 纪元起算的秒数。
func (d *E日期时间型) E取时间戳() int64 {
	return d.Time.Unix()
}

// E取时间戳毫秒 返回从 Unix 纪元起算的毫秒数。
func (d *E日期时间型) E取时间戳毫秒() int64 {
	return d.Time.UnixMilli()
}

// E取时间戳微秒 返回从 Unix 纪元起算的微秒数。
func (d *E日期时间型) E取时间戳微秒() int64 {
	return d.Time.UnixMicro()
}

// E取时间戳纳秒 返回从 Unix 纪元起算的纳秒数，日期须在 int64 可表示的范围内。
func (d *E日期时间型) E取时间戳纳秒() int64 {
	return d.Time.UnixNano()
}

// E时间到文本 按日期标记生成文本。空格式等同于 Y-m-d H:i:s。
// i 表示分钟，u 表示三位毫秒，N 表示周一为 1 的星期，t 表示当月天数。
// 反斜线可将紧随的标记作为普通字符输出。标准 Go 布局可用 Time.Format。
func (d *E日期时间型) E时间到文本(format string) string {
	switch format {
	case "", "Y-m-d H:i:s":
		return d.Time.Format(time.DateTime)
	case "Y-m-d":
		return d.Time.Format(time.DateOnly)
	case "H:i:s":
		return d.Time.Format(time.TimeOnly)
	default:
		return 日期格式(d, format)
	}
}

// E增减日期 在接收者上增减指定的年、月和日并返回接收者。负值表示往前推移，跨月会按日历归一化。
func (d *E日期时间型) E增减日期(年 int, 月 int, 日 int) *E日期时间型 {
	v := d.Time.AddDate(年, 月, 日)
	d.Time = &v
	return d
}

// E增减时间 在当前对象上增加指定的时、分、秒并返回接收者，负值表示向前推移。
func (d *E日期时间型) E增减时间(时, 分, 秒 int) *E日期时间型 {
	v := d.Time.Add(time.Duration(时)*time.Hour + time.Duration(分)*time.Minute + time.Duration(秒)*time.Second)
	d.Time = &v
	return d
}

// E大于 报告接收者表示的时刻是否晚于参数，两个时间对象均须有效。
func (d *E日期时间型) E大于(time *E日期时间型) bool {
	return d.Time.After(*time.Time)
}

// E小于 报告接收者表示的时刻是否早于参数，两个时间对象均须有效。
func (d *E日期时间型) E小于(time *E日期时间型) bool {
	return d.Time.Before(*time.Time)
}

// E等于 报告两个有效日期对象是否表示同一时刻。
func (d *E日期时间型) E等于(time *E日期时间型) bool {
	return d.Time.Equal(*time.Time)
}

// E到友好时间 返回相对于当前时间的中文描述。
//
// 按整秒、分钟、小时、天或每 30 天一个月计算。相差至少 365 天时返回“很久以前”或“很久以后”。
func (d *E日期时间型) E到友好时间() string {
	t, now := *d.Time, time.Now()
	delta, suffix := now.Sub(t), "前"
	if t.After(now) {
		delta, suffix = t.Sub(now), "后"
	}
	const day = 24 * time.Hour
	for _, unit := range [...]struct {
		limit, step time.Duration
		name        string
	}{
		{time.Minute, time.Second, " 秒"},
		{time.Hour, time.Minute, " 分钟"},
		{day, time.Hour, " 小时"},
		{30 * day, day, " 天"},
		{365 * day, 30 * day, " 个月"},
	} {
		if delta < unit.limit {
			return strconv.Itoa(int(delta/unit.step)) + unit.name + suffix
		}
	}
	return "很久以" + suffix
}

// E取现行时间 返回记录调用时刻的本地日期时间对象。
func E取现行时间() *E日期时间型 {
	now := time.Now()
	return &E日期时间型{Time: &now}
}

// E到时间 解析常用日期、日期时间和 RFC 3339 文本。缺少时区时使用本地时区。
// 解析失败仍返回对象，但 Time 字段为 nil，调用方法前应检查该字段。
func E到时间(s string) *E日期时间型 {
	s = strings.TrimSpace(s)
	// 年后的分隔符和时分秒字段确定候选格式。日历、时区和小数秒仍由标准库解析。
	var layout string
	switch {
	case len(s) < 8:
		return &E日期时间型{}
	case len(s) > 10 && s[10] == 'T':
		layout = time.RFC3339Nano
	case s[4] == '-':
		_, rest, hasTime := strings.Cut(s, ":")
		_, zone, hasZone := strings.Cut(rest, " ")
		switch {
		case !hasTime:
			layout = "2006-1-2"
		case !strings.Contains(rest, ":"):
			layout = "2006-1-2 15:04"
		case !hasZone:
			layout = "2006-1-2 15:04:05"
		case len(strings.TrimLeft(zone, " ")) == 5:
			layout = "2006-1-2 15:04:05 -0700"
		default:
			layout = "2006-1-2 15:04:05 -0700 MST"
		}
	case s[4] == '/':
		formats := [...]string{"2006/1/2", "2006/1/2 15:04", "2006/1/2 15:04:05"}
		layout = formats[min(2, strings.Count(s, ":"))]
	case s[4] == '0' || s[4] == '1':
		layout = "20060102"
		if len(s) > 8 {
			layout = "20060102150405"
		}
	case strings.HasPrefix(s[4:], "年"):
		layout = "2006年1月2日"
		if len(s) > 17 {
			layout = "2006年1月2日 15:04:05"
		}
	default:
		return &E日期时间型{}
	}
	v, err := time.ParseInLocation(layout, s, time.Local)
	if err != nil {
		return &E日期时间型{}
	}
	return &E日期时间型{Time: &v}
}

// E到时间从时间戳 按绝对值的十进制位数识别 Unix 时间戳，0 保留为零值时间。
// 1 至 10 位按秒、11 至 13 位按毫秒、14 至 16 位按微秒、17 至 19 位按纳秒计算。
func E到时间从时间戳(s int64) *E日期时间型 {
	var v time.Time
	switch {
	case s == 0:
	case s > -1e10 && s < 1e10:
		v = time.Unix(s, 0)
	case s > -1e13 && s < 1e13:
		v = time.UnixMilli(s)
	case s > -1e16 && s < 1e16:
		v = time.UnixMicro(s)
	default:
		v = time.Unix(0, s)
	}
	return &E日期时间型{Time: &v}
}

// E取时间戳 返回当前 Unix 时间戳，单位为秒。
func E取时间戳() int64 { return time.Now().Unix() }
