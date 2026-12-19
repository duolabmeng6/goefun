package datetime_test

import (
	"math/rand"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v3/datetime"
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
