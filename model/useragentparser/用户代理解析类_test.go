package useragentparser_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/model/useragentparser"
)

// TestE解析 核对系统和客户端的原始名称。
func TestE解析(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	if ua.Name != "Firefox" || ua.OS != "Windows" {
		t.Fatalf("识别为 %q / %q", ua.OS, ua.Name)
	}
}

// TestE用户代理解析类_E为安卓系统 比较已知样本和空标识。
func TestE用户代理解析类_E为安卓系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Linux; Android 12; Pixel 5) Chrome/98.0")
	if !ua.E为安卓系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为安卓系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为谷歌系统 比较已知样本和空标识。
func TestE用户代理解析类_E为谷歌系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/101.0")
	if !ua.E为谷歌系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为谷歌系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为IOS系统 比较已知样本和空标识。
func TestE用户代理解析类_E为IOS系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (iPhone; CPU iPhone OS 16_1 like Mac OS X) Mobile/15E148")
	if !ua.E为IOS系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为IOS系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为MacOS系统 比较已知样本和空标识。
func TestE用户代理解析类_E为MacOS系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1")
	if !ua.E为MacOS系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为MacOS系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为Linux系统 比较已知样本和空标识。
func TestE用户代理解析类_E为Linux系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; Linux x86_64) Firefox/118.0")
	if !ua.E为Linux系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为Linux系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为Windows系统 比较已知样本和空标识。
func TestE用户代理解析类_E为Windows系统(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	if !ua.E为Windows系统() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为Windows系统() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为谷歌浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为谷歌浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0.0.0 Safari/537.36")
	if !ua.E为谷歌浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为谷歌浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为火狐浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为火狐浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	if !ua.E为火狐浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为火狐浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为Edge浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为Edge浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0) Chrome/120.0 Edg/120.0")
	if !ua.E为Edge浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为Edge浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为Opera浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为Opera浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 Chrome/87.0 OPR/73.0")
	if !ua.E为Opera浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为Opera浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为OperaMini浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为OperaMini浏览器(t *testing.T) {
	ua := useragentparser.E解析("Opera/9.80 (Android; Opera Mini/36.2.2254/191.255; U; en) Presto/2.12")
	if !ua.E为OperaMini浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为OperaMini浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为Safari浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为Safari浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Version/15.4 Safari/605.1.15")
	if !ua.E为Safari浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为Safari浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为IE浏览器 比较已知样本和空标识。
func TestE用户代理解析类_E为IE浏览器(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.2; Trident/6.0)")
	if !ua.E为IE浏览器() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为IE浏览器() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为脸书机器人 比较已知样本和空标识。
func TestE用户代理解析类_E为脸书机器人(t *testing.T) {
	ua := useragentparser.E解析("facebookexternalhit/1.1")
	if !ua.E为脸书机器人() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为脸书机器人() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为谷歌机器人 比较已知样本和空标识。
func TestE用户代理解析类_E为谷歌机器人(t *testing.T) {
	ua := useragentparser.E解析("Mozilla/5.0 (compatible; Googlebot/2.1)")
	if !ua.E为谷歌机器人() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为谷歌机器人() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E为推特机器人 比较已知样本和空标识。
func TestE用户代理解析类_E为推特机器人(t *testing.T) {
	ua := useragentparser.E解析("Twitterbot/1.0")
	if !ua.E为推特机器人() {
		t.Fatalf("未识别 %q / %q", ua.OS, ua.Name)
	}
	if useragentparser.E解析("").E为推特机器人() {
		t.Fatal("空标识不应匹配")
	}
}

// TestE用户代理解析类_E取系统名称 核对六种系统的中文名称与缺省值。
func TestE用户代理解析类_E取系统名称(t *testing.T) {
	for _, tc := range []struct{ ua, want string }{
		{"Mozilla/5.0 (Linux; Android 12; Pixel 5) Chrome/98.0", useragentparser.E安卓系统},
		{"Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/101.0", useragentparser.E谷歌系统},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 16_1 like Mac OS X) Mobile/15E148", useragentparser.EIOS系统},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1", useragentparser.EMacOS系统},
		{"Mozilla/5.0 (X11; Linux x86_64) Firefox/118.0", useragentparser.ELinux系统},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3", useragentparser.EWindows系统},
		{"", "未知系统"},
	} {
		if got := useragentparser.E解析(tc.ua).E取系统名称(); got != tc.want {
			t.Errorf("输入 %q 识别为 %q，期望 %q", tc.ua, got, tc.want)
		}
	}
}

// TestE用户代理解析类_E取浏览器名称 核对浏览器、机器人和未知客户端的中文名称。
func TestE用户代理解析类_E取浏览器名称(t *testing.T) {
	for _, tc := range []struct{ ua, want string }{
		{"Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0.0.0 Safari/537.36", useragentparser.E谷歌浏览器},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3", useragentparser.E火狐浏览器},
		{"Mozilla/5.0 (Windows NT 10.0) Chrome/120.0 Edg/120.0", useragentparser.EEdge浏览器},
		{"Mozilla/5.0 Chrome/87.0 OPR/73.0", useragentparser.EOpera浏览器},
		{"Opera/9.80 (Android; Opera Mini/36.2.2254/191.255; U; en) Presto/2.12", useragentparser.EOperaMini浏览器},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Version/15.4 Safari/605.1.15", useragentparser.ESafari浏览器},
		{"Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.2; Trident/6.0)", useragentparser.EIE浏览器},
		{"facebookexternalhit/1.1", useragentparser.E脸书机器人},
		{"Mozilla/5.0 (compatible; Googlebot/2.1)", useragentparser.E谷歌机器人},
		{"Twitterbot/1.0", useragentparser.E推特机器人},
		{"", "未知名称"},
	} {
		if got := useragentparser.E解析(tc.ua).E取浏览器名称(); got != tc.want {
			t.Errorf("输入 %q 识别为 %q，期望 %q", tc.ua, got, tc.want)
		}
	}
}

// TestE用户代理解析类_E是否解析成功 检查版本已知和信息缺失两种输入。
func TestE用户代理解析类_E是否解析成功(t *testing.T) {
	if got := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3").E是否解析成功(); got != true {
		t.Errorf("得到 %v，期望 %v", got, true)
	}
	if got := useragentparser.E解析("").E是否解析成功(); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestE用户代理解析类_E取系统版本号 检查版本已知和信息缺失两种输入。
func TestE用户代理解析类_E取系统版本号(t *testing.T) {
	if got := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3").E取系统版本号(); got != "10.0.0" {
		t.Errorf("得到 %v，期望 %v", got, "10.0.0")
	}
	if got := useragentparser.E解析("").E取系统版本号(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE用户代理解析类_E取系统版本号2 检查版本已知和信息缺失两种输入。
func TestE用户代理解析类_E取系统版本号2(t *testing.T) {
	if got := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3").E取系统版本号2(); got != "10.0" {
		t.Errorf("得到 %v，期望 %v", got, "10.0")
	}
	if got := useragentparser.E解析("").E取系统版本号2(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE用户代理解析类_E取版本号 检查版本已知和信息缺失两种输入。
func TestE用户代理解析类_E取版本号(t *testing.T) {
	if got := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3").E取版本号(); got != "120.1.3" {
		t.Errorf("得到 %v，期望 %v", got, "120.1.3")
	}
	if got := useragentparser.E解析("").E取版本号(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestE用户代理解析类_E取版本号2 检查版本已知和信息缺失两种输入。
func TestE用户代理解析类_E取版本号2(t *testing.T) {
	if got := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3").E取版本号2(); got != "120.1" {
		t.Errorf("得到 %v，期望 %v", got, "120.1")
	}
	if got := useragentparser.E解析("").E取版本号2(); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}
