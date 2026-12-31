package sqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cache"
	"github.com/duolabmeng6/goefun/v2/cache/file"
	"github.com/duolabmeng6/goefun/v2/cache/memory"
	"github.com/duolabmeng6/goefun/v2/cache/sqlite"
)

// Benchmark缓存核账 按相同键名取出当日结账数字。两版均须得到相同结果。
func Benchmark缓存核账(b *testing.B) {
	db, err := sqlite.E打开Sqlite缓存器(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	for _, s := range []struct {
		name    string
		backend cache.E缓存接口
	}{
		{"内存", memory.NewMem缓存器()},
		{"文件", file.NewFile缓存器(b.TempDir())},
		{"SQLite", db},
	} {
		c := cache.New缓存类(s.backend)
		b.Run(s.name+"/未登记", func(b *testing.B) {
			for b.Loop() {
				if v, e := s.backend.Get("未登记"); v != nil || e == nil {
					b.Fatal(v, e)
				}
			}
		})
		for _, tc := range []struct {
			name  string
			value any
			want  int64
		}{
			{"长编号", int64(1 << 61), 1 << 61},
			{"件数", int64(386), 386},
			{"小数", 386.23, 386},
			{"文本", "2138416562611531777", 2138416562611531777},
		} {
			if err := c.Set("取件号", tc.value, 3600); err != nil {
				b.Fatal(err)
			}
			b.Run(s.name+"/存入"+tc.name, func(b *testing.B) {
				for b.Loop() {
					if err := c.Set("取件号", tc.value, 3600); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run(s.name+"/核对"+tc.name, func(b *testing.B) {
				var got int64
				for b.Loop() {
					got = c.GetInt("取件号")
				}
				if got != tc.want {
					b.Fatal(got)
				}
			})
			want := tc.value
			if s.name != "内存" {
				if v, ok := want.(int64); ok {
					want = float64(v)
				}
			}
			b.Run(s.name+"/原值"+tc.name, func(b *testing.B) {
				var got any
				for b.Loop() {
					got = c.Get("取件号")
				}
				if got != want {
					b.Fatal(got, want)
				}
			})
		}
	}
}

// Benchmark重新开店 分开测刚打开的私有内存库与已有文件库的首笔查询。
func Benchmark重新开店(b *testing.B) {
	path := filepath.Join(b.TempDir(), "门店.db")
	d := sqlite.NewSqlite缓存器(path)
	if err := d.Set("386", "已取", 3600); err != nil {
		b.Fatal(err)
	}
	if err := d.Close(); err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name, path string
		n          int
	}{
		{"新内存库", ":memory:", 0},
		{"内存首单", ":memory:", 1},
		{"重开已有文件", path, 0},
		{"重开查一单", path, 1},
		{"重开查十六单", path, 16},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				s := sqlite.NewSqlite缓存器(tc.path)
				for range tc.n {
					got, err := s.Get("386")
					if tc.path == path {
						if err != nil || got != "已取" {
							b.Fatal("重开", got, err)
						}
					} else if got != nil || err == nil {
						b.Fatal("空表", got, err)
					}
				}
				if err := s.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
