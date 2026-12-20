// 规则名、默认消息和格式约束沿用 GoFrame v2.4.1 的 gvalid，见仓库 LICENSE。
// Copyright (c) 2017 john@goframe.org https://goframe.org

package ginhelper

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/value"
)

const (
	valueMessage    = "The {field} value `{value}` "
	requiredMessage = "The {field} field is required"
)

// ruleMessages 的键同时限定可用的规则名。空消息的三个标记只控制执行顺序和匹配方式。
var ruleMessages = map[string]string{
	"after":                valueMessage + "must be after field {field1} value `{value1}`",
	"after-equal":          valueMessage + "must be after or equal to field {field1} value `{value1}`",
	"array":                valueMessage + "is not of valid array type",
	"bail":                 "",
	"bank-card":            valueMessage + "is not a valid bank card number",
	"before":               valueMessage + "must be before field {field1} value `{value1}`",
	"before-equal":         valueMessage + "must be before or equal to field {pattern}",
	"between":              valueMessage + "must be between {min} and {max}",
	"boolean":              valueMessage + "field must be true or false",
	"ci":                   "",
	"date":                 valueMessage + "is not a valid date",
	"date-format":          valueMessage + "does not match the format: {pattern}",
	"datetime":             valueMessage + "is not a valid datetime",
	"different":            valueMessage + "must be different from field {field1} value `{value1}`",
	"domain":               valueMessage + "is not a valid domain format",
	"email":                valueMessage + "is not a valid email address",
	"eq":                   valueMessage + "must be equal to field {field1} value `{value1}`",
	"float":                valueMessage + "is not of valid float type",
	"foreach":              "",
	"gt":                   valueMessage + "must be greater than field {field1} value `{value1}`",
	"gte":                  valueMessage + "must be greater than or equal to field {field1} value `{value1}`",
	"in":                   valueMessage + "is not in acceptable range: {pattern}",
	"integer":              valueMessage + "is not an integer",
	"ip":                   valueMessage + "is not a valid IP address",
	"ipv4":                 valueMessage + "is not a valid IPv4 address",
	"ipv6":                 valueMessage + "is not a valid IPv6 address",
	"json":                 valueMessage + "is not a valid JSON string",
	"length":               valueMessage + "length must be between {min} and {max}",
	"lt":                   valueMessage + "must be lesser than field {field1} value `{value1}`",
	"lte":                  valueMessage + "must be lesser than or equal to field {field1} value `{value1}`",
	"mac":                  valueMessage + "is not a valid MAC address",
	"max":                  valueMessage + "must be equal or lesser than {max}",
	"max-length":           valueMessage + "length must be equal or lesser than {max}",
	"min":                  valueMessage + "must be equal or greater than {min}",
	"min-length":           valueMessage + "length must be equal or greater than {min}",
	"not-eq":               valueMessage + "must not be equal to field {field1} value `{value1}`",
	"not-in":               valueMessage + "must not be in range: {pattern}",
	"not-regex":            valueMessage + "should not be in regex of: {pattern}",
	"passport":             valueMessage + "is not a valid passport format",
	"password":             valueMessage + "is not a valid passport format",
	"password2":            valueMessage + "is not a valid passport format",
	"password3":            valueMessage + "is not a valid passport format",
	"phone":                valueMessage + "is not a valid phone number",
	"phone-loose":          valueMessage + "is not a valid phone number",
	"postcode":             valueMessage + "is not a valid postcode format",
	"qq":                   valueMessage + "is not a valid QQ number",
	"regex":                valueMessage + "must be in regex of: {pattern}",
	"required":             requiredMessage,
	"required-if":          requiredMessage,
	"required-unless":      requiredMessage,
	"required-with":        requiredMessage,
	"required-with-all":    requiredMessage,
	"required-without":     requiredMessage,
	"required-without-all": requiredMessage,
	"resident-id":          valueMessage + "is not a valid resident id number",
	"same":                 valueMessage + "must be the same as field {field1} value `{value1}`",
	"size":                 valueMessage + "length must be {size}",
	"telephone":            valueMessage + "is not a valid telephone number",
	"url":                  valueMessage + "is not a valid URL address",
}

var repeatedSpace = regexp.MustCompile(`\s{2,}`)

// check 将原值用于空值和 JSON 判断，其余规则按文本校验。
func (r fieldRule) check(raw any, message string, fold bool) error {
	text := value.E到文本(raw)
	p := r.pattern
	var valid bool
	switch r.name {
	case "required", "required-without", "required-without-all":
		valid = hasContent(raw, text)
	case "required-if", "required-unless":
		required := matchesMissing(p)
		if r.name == "required-unless" {
			required = !required
		}
		valid = !required || hasContent(raw, text)
	case "required-with", "required-with-all", "different", "not-eq":
		// IVerify 没有关联字段，等价于所有关联值均缺失。
		return nil
	case "same", "eq", "gt", "gte", "lt", "lte":
		valid = false
	case "before", "after", "before-equal", "after-equal":
		cmp := compareZeroTime(text)
		switch r.name {
		case "before":
			valid = cmp < 0
		case "before-equal":
			valid = cmp <= 0
		case "after":
			valid = cmp > 0
		case "after-equal":
			valid = cmp >= 0
		}
	case "integer":
		_, err := strconv.Atoi(text)
		valid = err == nil
	case "float":
		_, err := strconv.ParseFloat(text, 64)
		valid = err == nil
	case "boolean":
		switch strings.ToLower(text) {
		case "", "0", "1", "true", "false", "on", "off", "yes", "no":
			return nil
		}
	case "size", "min-length", "max-length":
		n, err := strconv.Atoi(p)
		length := utf8.RuneCountInString(text)
		key, _, _ := strings.Cut(r.name, "-")
		valid = err == nil && (key == "min" && length >= n || key == "max" && length <= n || key == "size" && length == n)
		if !valid {
			message = strings.ReplaceAll(message, "{"+key+"}", strconv.Itoa(n))
		}
	case "min", "max":
		n, err := strconv.ParseFloat(text, 64)
		bound, parseErr := strconv.ParseFloat(p, 64)
		valid = err == nil && parseErr == nil && !(r.name == "min" && n < bound || r.name == "max" && n > bound)
		if !valid {
			message = strings.ReplaceAll(message, "{"+r.name+"}", strconv.FormatFloat(bound, 'f', -1, 64))
		}
	case "length", "between":
		lo, rest, _ := strings.Cut(p, ",")
		hi, _, _ := strings.Cut(rest, ",")
		lo, hi = strings.TrimSpace(lo), strings.TrimSpace(hi)
		if r.name == "length" {
			min, max := lengthBound(lo), lengthBound(hi)
			n := utf8.RuneCountInString(text)
			if n >= min && n <= max {
				return nil
			}
			lo, hi = strconv.Itoa(min), strconv.Itoa(max)
		} else {
			min, max := rangeBound(lo), rangeBound(hi)
			n, err := strconv.ParseFloat(text, 64)
			if err == nil && !(n < min || n > max) {
				return nil
			}
			lo, hi = strconv.FormatFloat(min, 'f', -1, 64), strconv.FormatFloat(max, 'f', -1, 64)
		}
		message = strings.NewReplacer("{min}", lo, "{max}", hi).Replace(message)
	case "in", "not-in":
		found := false
		for _, item := range strings.Split(p, ",") {
			item = strings.Trim(item, trimChars)
			if item == "" {
				continue
			}
			item = strings.TrimSpace(item)
			if text == item || fold && strings.EqualFold(text, item) {
				found = true
				break
			}
		}
		valid = found == (r.name == "in")
	case "regex", "not-regex":
		match := r.expression != nil && r.expression.MatchString(text)
		valid = match == (r.name == "regex")
	case "array":
		_, slice := raw.([]any)
		valid = slice || len(text) > 1 && text[0] == '[' && text[len(text)-1] == ']' && json.Valid([]byte(text))
	case "json":
		valid = json.Valid(value.E到字节集(raw))
	case "datetime", "date-format":
		layout := "2006-01-02 15:04:05"
		if r.name == "date-format" {
			layout = dateLayout(p)
		}
		_, err := time.ParseInLocation(layout, text, time.Local)
		valid = err == nil
	default:
		valid = validFormat(r.name, text)
	}
	if valid {
		return nil
	}
	switch r.name {
	case "same", "eq", "gt", "gte", "lt", "lte", "before", "after", "before-equal", "after-equal":
		message = strings.NewReplacer("{field1}", "", "{value1}", "").Replace(message)
	}
	if strings.Contains(message, "{") {
		message = strings.NewReplacer("{field}", "", "{attribute}", "", "{value}", text, "{pattern}", p).Replace(message)
		message = repeatedSpace.ReplaceAllString(message, " ")
	}
	if message == "" {
		message = "Validation Failed"
	}
	return errors.New(message)
}

// lengthBound 将缺失、格式错误或超出平台整数范围的长度按 0 比较。
func lengthBound(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// rangeBound 将缺失、格式错误或越界的区间参数按 0 比较。
func rangeBound(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return n
}

// hasContent 对 foreach 解出的数组或对象按元素个数判断是否为空。
func hasContent(raw any, text string) bool {
	switch v := raw.(type) {
	case []any:
		return len(v) != 0
	case map[string]any:
		return len(v) != 0
	}
	return text != ""
}

// matchesMissing 检查条件中的某个期望值是否与缺失字段的空文本相等。
func matchesMissing(pattern string) bool {
	items := strings.Split(pattern, ",")
	if len(items)%2 != 0 {
		return false
	}
	for i := 1; i < len(items); i += 2 {
		if items[i] == "" {
			return true
		}
	}
	return false
}
