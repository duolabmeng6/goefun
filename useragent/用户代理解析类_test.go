package useragent_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/useragent"
)

const windowsFirefox = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3"

// TestE解析 核对系统和客户端的原始名称。
func TestE解析(t *testing.T) {
	ua := useragent.E解析(windowsFirefox)
	if ua.Name != "Firefox" || ua.OS != "Windows" {
		t.Fatalf("输入 %q 识别为 %q / %q，期望 Windows / Firefox", windowsFirefox, ua.OS, ua.Name)
	}
}

// TestE用户代理解析类_分类 检查每个标识的系统、浏览器或机器人名称，以及各自的判断结果。
func TestE用户代理解析类_分类(t *testing.T) {
	for _, tc := range []struct{ os, client, input string }{
		{useragent.E安卓系统, useragent.E谷歌浏览器, "Mozilla/5.0 (Linux; Android 12; Pixel 5) Chrome/98.0"},
		{useragent.E谷歌系统, useragent.E谷歌浏览器, "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/101.0"},
		{useragent.EIOS系统, "未知名称", "Mozilla/5.0 (iPhone; CPU iPhone OS 16_1 like Mac OS X) Mobile/15E148"},
		{useragent.EMacOS系统, useragent.ESafari浏览器, "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1"},
		{useragent.ELinux系统, useragent.E火狐浏览器, "Mozilla/5.0 (X11; Linux x86_64) Firefox/118.0"},
		{useragent.EWindows系统, useragent.E火狐浏览器, windowsFirefox},
		{useragent.ELinux系统, useragent.E谷歌浏览器, "Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0.0.0 Safari/537.36"},
		{useragent.EWindows系统, useragent.EEdge浏览器, "Mozilla/5.0 (Windows NT 10.0) Chrome/120.0 Edg/120.0"},
		{"未知系统", useragent.EOpera浏览器, "Mozilla/5.0 Chrome/87.0 OPR/73.0"},
		{useragent.E安卓系统, useragent.EOperaMini浏览器, "Opera/9.80 (Android; Opera Mini/36.2.2254/191.255; U; en) Presto/2.12"},
		{useragent.EMacOS系统, useragent.ESafari浏览器, "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Version/15.4 Safari/605.1.15"},
		{useragent.EWindows系统, useragent.EIE浏览器, "Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.2; Trident/6.0)"},
		{"未知系统", useragent.E脸书机器人, "facebookexternalhit/1.1"},
		{"未知系统", useragent.E谷歌机器人, "Mozilla/5.0 (compatible; Googlebot/2.1)"},
		{"未知系统", useragent.E推特机器人, "Twitterbot/1.0"},
		{"未知系统", "未知名称", ""},
	} {
		t.Run(tc.os+"/"+tc.client, func(t *testing.T) {
			ua := useragent.E解析(tc.input)
			核对分类(t, tc.input, ua.E取系统名称(), tc.os, map[string]bool{
				useragent.E安卓系统:      ua.E为安卓系统(),
				useragent.E谷歌系统:      ua.E为谷歌系统(),
				useragent.EIOS系统:     ua.E为IOS系统(),
				useragent.EMacOS系统:   ua.E为MacOS系统(),
				useragent.ELinux系统:   ua.E为Linux系统(),
				useragent.EWindows系统: ua.E为Windows系统(),
			})
			核对分类(t, tc.input, ua.E取浏览器名称(), tc.client, map[string]bool{
				useragent.E谷歌浏览器:        ua.E为谷歌浏览器(),
				useragent.E火狐浏览器:        ua.E为火狐浏览器(),
				useragent.EEdge浏览器:      ua.E为Edge浏览器(),
				useragent.EOpera浏览器:     ua.E为Opera浏览器(),
				useragent.EOperaMini浏览器: ua.E为OperaMini浏览器(),
				useragent.ESafari浏览器:    ua.E为Safari浏览器(),
				useragent.EIE浏览器:        ua.E为IE浏览器(),
				useragent.E脸书机器人:        ua.E为脸书机器人(),
				useragent.E谷歌机器人:        ua.E为谷歌机器人(),
				useragent.E推特机器人:        ua.E为推特机器人(),
			})
		})
	}
}

// 核对分类 检查名称和同组的每个判断，未知类别应全部不匹配。
func 核对分类(t *testing.T, input, got, want string, matches map[string]bool) {
	t.Helper()
	if got != want {
		t.Errorf("输入 %q 识别为 %q，期望 %q", input, got, want)
	}
	for name, matched := range matches {
		if expected := name == want; matched != expected {
			t.Errorf("输入 %q，E为%s() 得到 %t，期望 %t", input, name, matched, expected)
		}
	}
}

// TestE用户代理解析类_E为谷歌系统 检查系统字段的两种 Chrome OS 写法。
func TestE用户代理解析类_E为谷歌系统(t *testing.T) {
	for _, os := range []string{"CrOS", "ChromeOS"} {
		ua := useragent.E用户代理解析类{OS: os}
		testcheck.Checkf(t, ua.E为谷歌系统(), "系统 %q 未识别为 Chrome OS", os)
		testcheck.Equalf(t, ua.E取系统名称(), useragent.E谷歌系统, "系统名 %q", os)
	}
}

// TestE用户代理解析类_版本 核对已知标识和空标识的解析状态、系统版本和客户端版本。
func TestE用户代理解析类_版本(t *testing.T) {
	for _, tc := range []struct {
		input                        string
		ok                           bool
		osFull, osShort, full, short string
	}{
		{windowsFirefox, true, "10.0.0", "10.0", "120.1.3", "120.1"},
		{"", false, "", "", "", ""},
	} {
		ua := useragent.E解析(tc.input)
		testcheck.Equalf(t, ua.E是否解析成功(), tc.ok, "输入 %q，E是否解析成功()", tc.input)
		testcheck.Equalf(t, ua.E取系统版本号(), tc.osFull, "输入 %q，E取系统版本号()", tc.input)
		testcheck.Equalf(t, ua.E取系统版本号2(), tc.osShort, "输入 %q，E取系统版本号2()", tc.input)
		testcheck.Equalf(t, ua.E取版本号(), tc.full, "输入 %q，E取版本号()", tc.input)
		testcheck.Equalf(t, ua.E取版本号2(), tc.short, "输入 %q，E取版本号2()", tc.input)
	}
}

// TestChromeOS构建号 系统字段里的体系结构和版本号不能混用，三段全部合法后才能写入。
func TestChromeOS构建号(t *testing.T) {
	for _, arch := range []string{"x86_64", "aarch64", "armv7l"} {
		prefix := "Mozilla/5.0 (X11; CrOS " + arch + " "
		const suffix = ") AppleWebKit/537.36 Chrome/124.0.6334.1 Safari/537.36"
		for _, tc := range []struct{ build, full, short string }{
			{"14541.0.0", "14541.0.0", "14541.0"}, {"14150.74.012", "14150.74.12", "14150.74"}, {"0.0.3", "0.0.3", "0.0"},
		} {
			line := prefix + tc.build + suffix
			u := useragent.E解析(line)
			if !u.E为谷歌系统() || u.OSVersion != tc.build || u.E取系统版本号() != tc.full || u.E取系统版本号2() != tc.short || u.E取版本号() != "124.0.6334" || u.String != line {
				t.Errorf("解析 %q 得到 %s / %s / %s", line, u.OSVersion, u.E取系统版本号(), u.E取版本号())
			}
		}
		for _, invalid := range []string{"14.1", "14..1", "14.1.0.1", "-14.1.0", "14.X.1", "14.1.0a", "14.1.4294967296"} {
			if got := useragent.E解析(prefix + invalid + suffix).E取系统版本号(); got != "" {
				t.Errorf("非法版本 %q 返回 %q", invalid, got)
			}
		}
	}
}
