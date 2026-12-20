// 格式约束参考 GoFrame v2.4.1 的 gvalid 和 gipv4，见仓库 LICENSE。
// Copyright (c) 2017 john@goframe.org https://goframe.org

package ginhelper

import (
	"net/netip"
	"regexp"
	"strings"
)

var formats = map[string]*regexp.Regexp{
	"date":        regexp.MustCompile(`\d{4}[.\-_/]?\d{2}[.\-_/]?\d{2}`),
	"domain":      regexp.MustCompile(`^([0-9a-zA-Z][0-9a-zA-Z-]{0,62}\.)+[a-zA-Z]{0,62}$`),
	"email":       regexp.MustCompile(`^[\w.-]+@[\w-]+(\.[\w-]+)+$`),
	"ipv4":        regexp.MustCompile(`^((25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(25[0-5]|2[0-4]\d|[01]?\d\d?)$`),
	"mac":         regexp.MustCompile(`^([0-9A-Fa-f]{2}[-:]){5}[0-9A-Fa-f]{2}$`),
	"passport":    regexp.MustCompile(`^[a-zA-Z]\w{5,17}$`),
	"password":    regexp.MustCompile(`^\S{6,18}$`),
	"phone":       regexp.MustCompile(`^1([3689]\d|4[5,7]|5[^4]|7[0,2,3,5,6,7,8])\d{8}$`),
	"phone-loose": regexp.MustCompile(`^1[3-9]\d{9}$`),
	"postcode":    regexp.MustCompile(`^\d{6}$`),
	"qq":          regexp.MustCompile(`^[1-9]\d{4,}$`),
	"resident-id": regexp.MustCompile(`^[1-9]\d{5}(1[89]|[23]\d)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[0-9X]$`),
	"telephone":   regexp.MustCompile(`^(\d{3,4}-?)?\d{7,8}$`),
	"url":         regexp.MustCompile(`(https?|ftp|file)://[-A-Za-z0-9+&@#/%?=~_|!:,.;]+[-A-Za-z0-9+&@#/%=~_|]`),
}

// validFormat 保持单字段格式检查的匹配范围，包括允许局部匹配的日期与网址。
func validFormat(name, text string) bool {
	switch name {
	case "ip", "ipv6":
		if name == "ip" && formats["ipv4"].MatchString(text) {
			return true
		}
		addr, err := netip.ParseAddr(text)
		if err != nil || !addr.Is6() || strings.ContainsAny(text, "%.") {
			return false
		}
		// 旧规则要求双冒号至少省略两组。
		return !strings.Contains(text, "::") || len(strings.FieldsFunc(text, func(r rune) bool { return r == ':' })) <= 6
	case "password2", "password3":
		if !formats["password"].MatchString(text) {
			return false
		}
		var lower, upper, digit, other bool
		for _, ch := range text {
			switch {
			case 'a' <= ch && ch <= 'z':
				lower = true
			case 'A' <= ch && ch <= 'Z':
				upper = true
			case '0' <= ch && ch <= '9':
				digit = true
			default:
				other = true
			}
		}
		return lower && upper && digit && (name == "password2" || other)
	case "resident-id":
		id := strings.ToUpper(strings.TrimSpace(text))
		if !formats[name].MatchString(id) {
			return false
		}
		sum := 0
		for i, weight := range [...]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2} {
			sum += int(id[i]-'0') * weight
		}
		return id[17] == "10X98765432"[sum%11]
	case "bank-card":
		sum := 0
		for i := len(text) - 1; i >= 0; i-- {
			n := int(text[i] - '0')
			if (len(text)-i)%2 == 0 {
				n *= 2
				if n > 9 {
					n -= 9
				}
			}
			sum += n
		}
		return sum%10 == 0
	}
	return formats[name].MatchString(text)
}
