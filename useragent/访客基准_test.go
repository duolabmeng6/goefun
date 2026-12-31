package useragent_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/useragent"
)

// Benchmark访客报表 分开测量解析请求头、取已解析记录的中文名称和版本号，以及包含六个字段的完整报表。
func Benchmark访客报表(b *testing.B) {
	for _, tc := range []struct{ label, header, os, name string }{
		{"安卓", "Mozilla/5.0 (Linux; Android 14; Phone) Chrome/131.0.11.77 Mobile Safari/537.36", useragent.E安卓系统, useragent.E谷歌浏览器},
		{"桌面", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/127.0.2", useragent.EWindows系统, useragent.E火狐浏览器},
		{"平板", "Mozilla/5.0 (iPad; CPU OS 17_4 like Mac OS X) AppleWebKit/605.1.15 Version/17.4 Mobile/15E148 Safari/604.1", useragent.EIOS系统, useragent.ESafari浏览器},
		{"系统构建号", "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/124.0", useragent.E谷歌系统, useragent.E谷歌浏览器},
		{"空白", "", "未知系统", "未知名称"},
	} {
		u := useragent.E解析(tc.header)
		if u.E取系统名称() != tc.os || u.E取浏览器名称() != tc.name {
			b.Fatal(tc.label, u.OS, u.Name)
		}
		b.Run("名称/"+tc.label, func(b *testing.B) {
			for b.Loop() {
				u.E取系统名称()
				u.E取浏览器名称()
			}
		})
		b.Run("版本/"+tc.label, func(b *testing.B) {
			for b.Loop() {
				u.E取系统版本号()
				u.E取系统版本号2()
				u.E取版本号()
				u.E取版本号2()
			}
		})
		b.Run("解析/"+tc.label, func(b *testing.B) {
			for b.Loop() {
				useragent.E解析(tc.header)
			}
		})
		b.Run("整行/"+tc.label, func(b *testing.B) {
			for b.Loop() {
				p := useragent.E解析(tc.header)
				p.E取系统名称()
				p.E取浏览器名称()
				p.E取系统版本号()
				p.E取系统版本号2()
				p.E取版本号()
				p.E取版本号2()
			}
		})
	}
}
