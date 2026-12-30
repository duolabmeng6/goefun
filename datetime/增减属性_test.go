package datetime_test

import (
	"math/rand"
	"strconv"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/duolabmeng6/goefun/v2/datetime"
)

// Test增减秒数属性 用 Unix 秒而非累加时间段核对有符号时分秒，检查跨日、纳秒和时区保留。
func Test增减秒数属性(t *testing.T) {
	r := rand.New(rand.NewSource(946))
	for _, zone := range []*time.Location{time.UTC, time.FixedZone("东八区", 8*3600), time.FixedZone("西三区半", -12600)} {
		for i := 0; i < 1024; i++ {
			start := time.Unix(r.Int63n(8000000000)-4000000000, int64(r.Intn(1000000000))).In(zone)
			original := start
			x := &datetime.E日期时间型{Time: &start}
			h, m, s := r.Intn(2001)-1000, r.Intn(481)-240, r.Intn(481)-240
			got := x.E增减时间(h, m, s)
			if got != x || got.E取时间戳() != original.Unix()+int64(h*3600+m*60+s) || x.Time.Nanosecond() != original.Nanosecond() || x.Time.Location() != zone {
				t.Fatalf("起点 %v 加 %d 时 %d 分 %d 秒，结果 %v", original, h, m, s, x.Time)
			}
			if v := x.E增减时间(-h, -m, -s); !v.Time.Equal(original) {
				t.Fatalf("逆操作得到 %v，期望 %v", v.Time, original)
			}
		}
	}
}

// Test月末跳时属性 对照一个公历周期，覆盖亚速尔群岛在 2024 年 3 月 31 日跳过零点的情况。
func Test月末跳时属性(t *testing.T) {
	loc, err := time.LoadLocation("Atlantic/Azores")
	if err != nil {
		t.Fatal(err)
	}
	// 此刻的 UTC 日期已进入三月，当地仍是闰年二月。
	last := time.Date(2024, 2, 29, 23, 30, 0, 0, loc)
	if d := (&datetime.E日期时间型{Time: &last}).E取月天数(); d != 29 {
		t.Fatalf("%s 的月天数为 %d，期望 29", last, d)
	}
	for y := 1800; y < 2200; y++ {
		for m := time.January; m <= time.December; m++ {
			stamp := time.Date(y, m, 15, 12, 0, 0, 0, loc)
			d := datetime.E日期时间型{Time: &stamp}
			want := int64(time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day())
			if n, s := d.E取月天数(), d.E时间到文本("t"); n != want || s != strconv.FormatInt(want, 10) {
				t.Errorf("%s 月天数 %d，标记 t 得到 %q，期望 %d", stamp, n, s, want)
			}
		}
	}
}

// Benchmark月结 核对闰年二月在三个时区的天数及格式标记，计时输入在两版中有相同结果。
func Benchmark月结(b *testing.B) {
	loc, err := time.LoadLocation("Atlantic/Azores")
	if err != nil {
		b.Fatal(err)
	}
	for _, zone := range []*time.Location{time.UTC, time.FixedZone("东八区", 8*3600), loc} {
		stamp := time.Date(2024, 2, 13, 11, 30, 0, 0, zone)
		d := datetime.E日期时间型{Time: &stamp}
		b.Run(zone.String()+"/天数", func(b *testing.B) {
			var n int64
			for b.Loop() {
				n = d.E取月天数()
			}
			if n != 29 {
				b.Fatal(n)
			}
		})
		b.Run(zone.String()+"/标记", func(b *testing.B) {
			var s string
			for b.Loop() {
				s = d.E时间到文本("t")
			}
			if s != "29" {
				b.Fatal(s)
			}
		})
	}
}
