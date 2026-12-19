package ecore

import (
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"time"
)

// 日期操作的设计参考 https://github.com/uniplaces/carbon 。

// E日期时间型 保存日期和时间。调用各方法前须确保 Time 字段非 nil。
type E日期时间型 struct {
	Time *gtime.Time
}

// New日期时间型 创建记录当前本地时间的日期对象。
func New日期时间型() *E日期时间型 {
	return &E日期时间型{Time: gtime.Now()}
}

// E取星期几 返回 ISO 星期序号，星期一为 1，星期日为 7。
func (this *E日期时间型) E取星期几() int64 {
	return E到整数(this.Time.Format("N"))
}

// E取月天数 返回当前对象所在月份的天数，考虑闰年。
func (this *E日期时间型) E取月天数() int64 {
	return E到整数(this.Time.Format("t"))
}

// E取年份 返回公历年份。
func (this *E日期时间型) E取年份() int64 {
	return E到整数(this.Time.Format("Y"))
}

// E取月份 返回月份序号，范围为 1 到 12。
func (this *E日期时间型) E取月份() int64 {
	return E到整数(this.Time.Format("m"))
}

// E取日 返回月份中的日期，从 1 开始。
func (this *E日期时间型) E取日() int64 {
	return E到整数(this.Time.Format("d"))
}

// E取小时 按 24 小时制返回小时数，范围为 0 到 23。
func (this *E日期时间型) E取小时() int64 {
	return E到整数(this.Time.Format("H"))
}

// E取分钟 返回当前小时内的分钟数，范围为 0 到 59。
func (this *E日期时间型) E取分钟() int64 {
	return E到整数(this.Time.Format("i"))
}

// E取秒 返回当前分钟内的秒数，范围为 0 到 59。
func (this *E日期时间型) E取秒() int64 {
	return E到整数(this.Time.Format("s"))
}

// E取毫秒 返回当前秒内的毫秒数，范围为 0 到 999。
func (this *E日期时间型) E取毫秒() int64 {
	return E到整数(this.Time.Millisecond())
}

// E取微秒 返回当前秒内的微秒数，范围为 0 到 999999。
func (this *E日期时间型) E取微秒() int64 {
	return E到整数(this.Time.Microsecond())
}

// E取纳秒 返回当前秒内的纳秒数，范围为 0 到 999999999。
func (this *E日期时间型) E取纳秒() int64 {
	return E到整数(this.Time.Nanosecond())
}

// E取时间戳 返回从 Unix 纪元起算的秒数。
func (this *E日期时间型) E取时间戳() int64 {
	return this.Time.Timestamp()
}

// E取时间戳毫秒 返回从 Unix 纪元起算的毫秒数。
func (this *E日期时间型) E取时间戳毫秒() int64 {
	return this.Time.TimestampMilli()
}

// E取时间戳微秒 返回从 Unix 纪元起算的微秒数。
func (this *E日期时间型) E取时间戳微秒() int64 {
	return this.Time.TimestampMicro()
}

// E取时间戳纳秒 返回从 Unix 纪元起算的纳秒数，日期须在 int64 可表示的范围内。
func (this *E日期时间型) E取时间戳纳秒() int64 {
	return this.Time.TimestampNano()
}

// E时间到文本 使用 GoFrame 日期格式生成文本。空格式等同于 Y-m-d H:i:s，其中 i 表示分钟。
func (this *E日期时间型) E时间到文本(format string) string {
	if format == "" {
		format = "Y-m-d H:i:s"
	}
	return this.Time.Format(format)
}

// E增减日期 在接收者上增减指定的年、月和日并返回接收者。负值表示往前推移，跨月会按日历归一化。
func (this *E日期时间型) E增减日期(年 int, 月 int, 日 int) *E日期时间型 {
	this.Time = this.Time.AddDate(年, 月, 日)
	return this
}

// E增减时间 接收时、分、秒的增量并返回接收者。
//
// 当前实现忽略底层计算返回的新时间，因此对象的时间值保持不变。需要偏移时请显式计算目标时间。
func (this *E日期时间型) E增减时间(时 int, 分 int, 秒 int) *E日期时间型 {
	if 时 != 0 {
		this.Time.AddStr(E到文本(时) + "h")
	}
	if 分 != 0 {
		this.Time.AddStr(E到文本(分) + "m")
	}
	if 秒 != 0 {
		this.Time.AddStr(E到文本(秒) + "s")
	}
	return this
}

// E大于 报告接收者表示的时刻是否晚于参数，两个时间对象均须有效。
func (this *E日期时间型) E大于(time *E日期时间型) bool {
	return this.Time.After(time.Time)
}

// E小于 报告接收者表示的时刻是否早于参数，两个时间对象均须有效。
func (this *E日期时间型) E小于(time *E日期时间型) bool {
	return this.Time.Before(time.Time)
}

// E等于 报告两个有效日期对象是否表示同一时刻。
func (this *E日期时间型) E等于(time *E日期时间型) bool {
	return this.Time.Equal(time.Time)
}

// E到友好时间 返回相对于当前时间的中文描述。
//
// 按整秒、分钟、小时、天或每 30 天一个月计算。相差至少 365 天时返回“很久以前”或“很久以后”。
func (this *E日期时间型) E到友好时间() string {
	t := this.Time.Time
	now := time.Now()
	duration := now.Sub(t)
	if duration < 0 {
		duration = -duration
		if duration < time.Minute {
			return fmt.Sprintf("%d 秒后", int(duration.Seconds()))
		} else if duration < time.Hour {
			return fmt.Sprintf("%d 分钟后", int(duration.Minutes()))
		} else if duration < time.Hour*24 {
			return fmt.Sprintf("%d 小时后", int(duration.Hours()))
		} else if duration < time.Hour*24*30 {
			return fmt.Sprintf("%d 天后", int(duration.Hours()/24))
		} else if duration < time.Hour*24*365 {
			return fmt.Sprintf("%d 个月后", int(duration.Hours()/24/30))
		} else {
			return "很久以后"
		}
	} else {
		if duration < time.Minute {
			return fmt.Sprintf("%d 秒前", int(duration.Seconds()))
		} else if duration < time.Hour {
			return fmt.Sprintf("%d 分钟前", int(duration.Minutes()))
		} else if duration < time.Hour*24 {
			return fmt.Sprintf("%d 小时前", int(duration.Hours()))
		} else if duration < time.Hour*24*30 {
			return fmt.Sprintf("%d 天前", int(duration.Hours()/24))
		} else if duration < time.Hour*24*365 {
			return fmt.Sprintf("%d 个月前", int(duration.Hours()/24/30))
		} else {
			return "很久以前"
		}
	}
}

// E取现行时间 返回记录调用时刻的本地日期时间对象。
func E取现行时间() *E日期时间型 {
	this := new(E日期时间型)
	this.Time = gtime.Now()
	return this
}

// E到时间 解析日期时间文本。解析失败时仍返回对象，但其 Time 字段为 nil，使用前应检查该字段。
func E到时间(s string) *E日期时间型 {
	this := new(E日期时间型)
	if t, err := gtime.StrToTime(s); err == nil {
		this.Time = t
	}
	return this
}

// E到时间从时间戳 将时间戳转成日期对象。0 返回零值时间，其他不超过十亿的值按 Unix 秒解析。
//
// 较大的正值由 GoFrame 按位数推断精度，常用的十位秒值和十三位毫秒值均可使用。
func E到时间从时间戳(s int64) *E日期时间型 {
	this := new(E日期时间型)
	this.Time = gtime.NewFromTimeStamp(s)
	return this
}

// E取时间戳 返回当前 Unix 时间戳，单位为秒。
func E取时间戳() int64 {
	return gtime.Now().Timestamp()
}
