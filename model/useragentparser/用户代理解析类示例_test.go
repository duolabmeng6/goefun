package useragentparser_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/model/useragentparser"
)

// 从浏览器标识中同时提取系统和客户端。
func ExampleE解析() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.OS, ua.Name)
	// Output:
	// Windows Firefox
}

// 识别 Android 的请求头样本。
func ExampleE用户代理解析类_E为安卓系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (Linux; Android 12; Pixel 5) Chrome/98.0")
	fmt.Println(ua.E为安卓系统())
	// Output:
	// true
}

// 识别 Chrome OS 的请求头样本。
func ExampleE用户代理解析类_E为谷歌系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/101.0")
	fmt.Println(ua.E为谷歌系统())
	// Output:
	// true
}

// 识别 iOS 的请求头样本。
func ExampleE用户代理解析类_E为IOS系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (iPhone; CPU iPhone OS 16_1 like Mac OS X) Mobile/15E148")
	fmt.Println(ua.E为IOS系统())
	// Output:
	// true
}

// 识别 macOS 的请求头样本。
func ExampleE用户代理解析类_E为MacOS系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1")
	fmt.Println(ua.E为MacOS系统())
	// Output:
	// true
}

// 识别 Linux 的请求头样本。
func ExampleE用户代理解析类_E为Linux系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; Linux x86_64) Firefox/118.0")
	fmt.Println(ua.E为Linux系统())
	// Output:
	// true
}

// 识别 Windows 的请求头样本。
func ExampleE用户代理解析类_E为Windows系统() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E为Windows系统())
	// Output:
	// true
}

// 识别 Chrome 的请求头样本。
func ExampleE用户代理解析类_E为谷歌浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 (X11; Linux x86_64) Chrome/120.0.0.0 Safari/537.36")
	fmt.Println(ua.E为谷歌浏览器())
	// Output:
	// true
}

// 识别 Firefox 的请求头样本。
func ExampleE用户代理解析类_E为火狐浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E为火狐浏览器())
	// Output:
	// true
}

// 识别 Edge 的请求头样本。
func ExampleE用户代理解析类_E为Edge浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0) Chrome/120.0 Edg/120.0")
	fmt.Println(ua.E为Edge浏览器())
	// Output:
	// true
}

// 识别 Opera 的请求头样本。
func ExampleE用户代理解析类_E为Opera浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 Chrome/87.0 OPR/73.0")
	fmt.Println(ua.E为Opera浏览器())
	// Output:
	// true
}

// 识别 Opera Mini 的请求头样本。
func ExampleE用户代理解析类_E为OperaMini浏览器() {
	ua := useragentparser.E解析("Opera/9.80 (Android; Opera Mini/36.2.2254/191.255; U; en) Presto/2.12")
	fmt.Println(ua.E为OperaMini浏览器())
	// Output:
	// true
}

// 识别 Safari 的请求头样本。
func ExampleE用户代理解析类_E为Safari浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Version/15.4 Safari/605.1.15")
	fmt.Println(ua.E为Safari浏览器())
	// Output:
	// true
}

// 识别 Internet Explorer 的请求头样本。
func ExampleE用户代理解析类_E为IE浏览器() {
	ua := useragentparser.E解析("Mozilla/5.0 (compatible; MSIE 10.0; Windows NT 6.2; Trident/6.0)")
	fmt.Println(ua.E为IE浏览器())
	// Output:
	// true
}

// 识别 Facebook 的链接预览程序 的请求头样本。
func ExampleE用户代理解析类_E为脸书机器人() {
	ua := useragentparser.E解析("facebookexternalhit/1.1")
	fmt.Println(ua.E为脸书机器人())
	// Output:
	// true
}

// 识别 Googlebot 的请求头样本。
func ExampleE用户代理解析类_E为谷歌机器人() {
	ua := useragentparser.E解析("Mozilla/5.0 (compatible; Googlebot/2.1)")
	fmt.Println(ua.E为谷歌机器人())
	// Output:
	// true
}

// 识别 Twitterbot 的请求头样本。
func ExampleE用户代理解析类_E为推特机器人() {
	ua := useragentparser.E解析("Twitterbot/1.0")
	fmt.Println(ua.E为推特机器人())
	// Output:
	// true
}

// 读取 Windows 上 Firefox 样本的操作系统名称。
func ExampleE用户代理解析类_E取系统名称() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取系统名称())
	// Output:
	// Windows系统
}

// 读取 Windows 上 Firefox 样本的浏览器名称。
func ExampleE用户代理解析类_E取浏览器名称() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取浏览器名称())
	// Output:
	// 火狐浏览器
}

// 读取 Windows 上 Firefox 样本的识别状态。
func ExampleE用户代理解析类_E是否解析成功() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E是否解析成功())
	// Output:
	// true
}

// 读取 Windows 上 Firefox 样本的三段系统版本。
func ExampleE用户代理解析类_E取系统版本号() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取系统版本号())
	// Output:
	// 10.0.0
}

// 读取 Windows 上 Firefox 样本的两段系统版本。
func ExampleE用户代理解析类_E取系统版本号2() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取系统版本号2())
	// Output:
	// 10.0
}

// 读取 Windows 上 Firefox 样本的三段客户端版本。
func ExampleE用户代理解析类_E取版本号() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取版本号())
	// Output:
	// 120.1.3
}

// 读取 Windows 上 Firefox 样本的两段客户端版本。
func ExampleE用户代理解析类_E取版本号2() {
	ua := useragentparser.E解析("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Gecko/20100101 Firefox/120.1.3")
	fmt.Println(ua.E取版本号2())
	// Output:
	// 120.1
}
