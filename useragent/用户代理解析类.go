// Package useragent 解析 User-Agent 字符串中的操作系统、浏览器和机器人标识。
package useragent

import (
	"strconv"
	"strings"

	"github.com/mileusna/useragent"
)

// E用户代理类型 定义了各种操作系统、浏览器和机器人的常量。
type E用户代理类型 struct{}

// 操作系统常量
const (
	EWindows系统 = "Windows系统"
	E安卓系统      = "安卓系统"
	EMacOS系统   = "MacOS系统"
	EIOS系统     = "IOS系统"
	ELinux系统   = "Linux系统"
	E谷歌系统      = "谷歌系统"
)

// 浏览器常量
const (
	EOpera浏览器     = "Opera浏览器"
	EOperaMini浏览器 = "OperaMini浏览器"
	E谷歌浏览器        = "谷歌浏览器"
	E火狐浏览器        = "火狐浏览器"
	EIE浏览器        = "IE浏览器"
	ESafari浏览器    = "Safari浏览器"
	EEdge浏览器      = "Edge浏览器"
)

// 机器人常量
const (
	E谷歌机器人 = "谷歌机器人"
	E推特机器人 = "推特机器人"
	E脸书机器人 = "脸书机器人"
)

// E用户代理版本号类 表示版本号结构。
type E用户代理版本号类 useragent.VersionNo

// E用户代理解析类 是核心解析类,包含了解析后的用户代理信息。
type E用户代理解析类 useragent.UserAgent

// E解析 按 User-Agent 字符串推测系统、客户端和版本信息。请求头由客户端提供，不能用于确认真实身份。
// 识别为 Chrome OS 时，从标准 CrOS 属性读取三段数字组成的系统构建号。
func E解析(文本 string) E用户代理解析类 {
	u := useragent.Parse(文本)
	if u.OS == useragent.ChromeOS {
		修正构建号(&u)
	}
	return E用户代理解析类(u)
}

// 修正构建号 从 CrOS 属性取三段数字。useragent v1.3.5 在 OSVersion 字段中留下的是体系结构。
func 修正构建号(u *useragent.UserAgent) {
	prefix := "CrOS " + u.OSVersion + " "
	for attr := range strings.FieldsFuncSeq(u.String, func(r rune) bool { return r == '(' || r == ')' || r == ';' }) {
		version, ok := strings.CutPrefix(strings.TrimSpace(attr), prefix)
		if !ok {
			continue
		}
		rest := version
		var v useragent.VersionNo
		for i, field := range [...]*int{&v.Major, &v.Minor, &v.Patch} {
			part, tail, more := strings.Cut(rest, ".")
			rest = tail
			n, err := strconv.ParseUint(part, 10, 31)
			if err != nil || more != (i < 2) {
				return
			}
			*field = int(n)
		}
		u.OSVersion, u.OSVersionNo = version, v
		return
	}
}

// E为安卓系统 报告解析结果是否标识为 Android。
func (u E用户代理解析类) E为安卓系统() bool {
	return u.OS == useragent.Android
}

// E为谷歌系统 报告解析结果是否标识为 Chrome OS。
func (u E用户代理解析类) E为谷歌系统() bool {
	return u.OS == useragent.ChromeOS || u.OS == useragent.CrOS
}

// E为IOS系统 报告解析结果是否标识为 iOS。
func (u E用户代理解析类) E为IOS系统() bool {
	return u.OS == useragent.IOS
}

// E为MacOS系统 报告解析结果是否标识为 macOS。
func (u E用户代理解析类) E为MacOS系统() bool {
	return u.OS == useragent.MacOS
}

// E为Linux系统 报告解析结果是否标识为 Linux。
func (u E用户代理解析类) E为Linux系统() bool {
	return u.OS == useragent.Linux
}

// E为Windows系统 报告解析结果是否标识为 Windows。
func (u E用户代理解析类) E为Windows系统() bool {
	return u.OS == useragent.Windows
}

// E为谷歌浏览器 报告解析结果是否标识为 Chrome。
func (u E用户代理解析类) E为谷歌浏览器() bool {
	return u.Name == useragent.Chrome
}

// E为火狐浏览器 报告解析结果是否标识为 Firefox。
func (u E用户代理解析类) E为火狐浏览器() bool {
	return u.Name == useragent.Firefox
}

// E为Edge浏览器 报告解析结果是否标识为 Edge。
func (u E用户代理解析类) E为Edge浏览器() bool {
	return u.Name == useragent.Edge
}

// E为Opera浏览器 报告解析结果是否标识为 Opera。
func (u E用户代理解析类) E为Opera浏览器() bool {
	return u.Name == useragent.Opera
}

// E为OperaMini浏览器 报告解析结果是否标识为 Opera Mini。
func (u E用户代理解析类) E为OperaMini浏览器() bool {
	return u.Name == useragent.OperaMini
}

// E为Safari浏览器 报告解析结果是否标识为 Safari。
func (u E用户代理解析类) E为Safari浏览器() bool {
	return u.Name == useragent.Safari
}

// E为IE浏览器 报告解析结果是否标识为 Internet Explorer。
func (u E用户代理解析类) E为IE浏览器() bool {
	return u.Name == useragent.InternetExplorer
}

// E为脸书机器人 报告解析结果是否标识为 Facebook 的链接预览程序。
func (u E用户代理解析类) E为脸书机器人() bool {
	return u.Name == useragent.FacebookExternalHit
}

// E为谷歌机器人 报告解析结果是否标识为 Googlebot。
func (u E用户代理解析类) E为谷歌机器人() bool {
	return u.Name == useragent.Googlebot
}

// E为推特机器人 报告解析结果是否标识为 Twitterbot。
func (u E用户代理解析类) E为推特机器人() bool {
	return u.Name == useragent.Twitterbot
}

// E取系统名称 返回已知系统的中文名称，未匹配时返回“未知系统”。
func (u E用户代理解析类) E取系统名称() string {
	switch u.OS {
	case useragent.Android:
		return E安卓系统
	case useragent.ChromeOS, useragent.CrOS:
		return E谷歌系统
	case useragent.IOS:
		return EIOS系统
	case useragent.MacOS:
		return EMacOS系统
	case useragent.Windows:
		return EWindows系统
	case useragent.Linux:
		return ELinux系统
	default:
		return "未知系统"
	}
}

// E取浏览器名称 返回已知浏览器或机器人的中文名称，未匹配时返回“未知名称”。
func (u E用户代理解析类) E取浏览器名称() string {
	switch u.Name {
	case useragent.Chrome:
		return E谷歌浏览器
	case useragent.Firefox:
		return E火狐浏览器
	case useragent.Edge:
		return EEdge浏览器
	case useragent.Opera:
		return EOpera浏览器
	case useragent.OperaMini:
		return EOperaMini浏览器
	case useragent.Safari:
		return ESafari浏览器
	case useragent.InternetExplorer:
		return EIE浏览器
	case useragent.FacebookExternalHit:
		return E脸书机器人
	case useragent.Googlebot:
		return E谷歌机器人
	case useragent.Twitterbot:
		return E推特机器人
	default:
		return "未知名称"
	}
}

// E是否解析成功 报告底层解析器能否识别用户代理。识别成功并不表示系统和版本字段都存在。
func (u E用户代理解析类) E是否解析成功() bool {
	return !useragent.UserAgent(u).IsUnknown()
}

// E取系统版本号 以主版本、次版本和补丁号三段文本表示操作系统版本，缺失时返回空串。
func (u E用户代理解析类) E取系统版本号() string {
	return 版本文本(u.OSVersionNo, true)
}

// E取系统版本号2 以主版本和次版本两段文本表示操作系统版本，缺失时返回空串。
func (u E用户代理解析类) E取系统版本号2() string {
	return 版本文本(u.OSVersionNo, false)
}

// E取版本号 以主版本、次版本和补丁号三段文本表示客户端版本，缺失时返回空串。
func (u E用户代理解析类) E取版本号() string {
	return 版本文本(u.VersionNo, true)
}

// E取版本号2 以主版本和次版本两段文本表示客户端版本，缺失时返回空串。
func (u E用户代理解析类) E取版本号2() string {
	return 版本文本(u.VersionNo, false)
}

// 版本文本 按两段或三段显示已有版本，三段都为零表示缺失。
func 版本文本(v useragent.VersionNo, full bool) string {
	if v == (useragent.VersionNo{}) {
		return ""
	}
	var buf [64]byte
	dst := strconv.AppendInt(buf[:0], int64(v.Major), 10)
	dst = strconv.AppendInt(append(dst, '.'), int64(v.Minor), 10)
	if full {
		dst = strconv.AppendInt(append(dst, '.'), int64(v.Patch), 10)
	}
	return string(dst)
}
