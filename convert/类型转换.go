// Package convert 提供常用的数值、文本、字节和结构体转换，只依赖 Go 标准库。
package convert

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// E到字节集 将文本按原始字节转换，字节切片直接返回，nil 返回 nil。
// 数组和切片中的整数都在 0 到 255 之间时逐元素取字节。其他值先用 [E到文本] 转换。
func E到字节集(value any) []byte {
	switch x := value.(type) {
	case nil:
		return nil
	case []byte:
		return x
	case string:
		return []byte(x)
	case interface{ Bytes() []byte }:
		return x.Bytes()
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Array || v.Kind() == reflect.Slice {
		b := make([]byte, v.Len())
		for i := range b {
			item := v.Index(i)
			if item.Kind() == reflect.Interface && !item.IsNil() {
				item = item.Elem()
			}
			switch item.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				if n := item.Int(); n >= 0 && n <= 255 {
					b[i] = byte(n)
					continue
				}
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				if n := item.Uint(); n <= 255 {
					b[i] = byte(n)
					continue
				}
			}
			return []byte(E到文本(value))
		}
		return b
	}
	return []byte(E到文本(value))
}

// E到字节 将输入转换为单个无符号字节。整数超出范围时只保留低八位。
func E到字节(value any) byte { return byte(E到整数(value)) }

// E到整数 将整数、十进制文本、浮点数或逻辑值转换为 int64。小数先向零截断，再检查范围。
// 无效文本、非有限浮点数或截断后超出 int64 范围的值返回 0，true 返回 1。
//
// 十进制文本支持科学计数法，直接按十进制截断。例如 "1.999999999999999999e2" 返回 199。
// 传入浮点数时按实际存储的值截断。自定义了文本格式的浮点类型沿用其格式化结果。
func E到整数(value any) int64 {
	switch x := value.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case float64:
		return truncateFloat(x)
	case string:
		return parseInteger(strings.TrimSpace(x))
	case []byte:
		return parseInteger(strings.TrimSpace(string(x)))
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return 0
		}
		return int64(v.Uint())
	case reflect.Float32, reflect.Float64:
		switch value.(type) {
		case fmt.Stringer, fmt.Formatter, error:
		default:
			return truncateFloat(v.Float())
		}
	case reflect.Bool:
		if v.Bool() {
			return 1
		}
		return 0
	}
	return parseInteger(strings.TrimSpace(E到文本(value)))
}

// truncateFloat 将浮点值向零截断，非有限值和越界值返回 0。
func truncateFloat(n float64) int64 {
	if n >= math.MinInt64 && n < 1<<63 {
		return int64(n)
	}
	return 0
}

// parseInteger 将十进制文本向零截断，保留原有的十六进制浮点写法。
func parseInteger(text string) int64 {
	s := text
	negative := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		negative, s = s[0] == '-', s[1:]
	}
	if (strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X")) && strings.ContainsAny(s, ".eE") {
		n, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0
		}
		return truncateFloat(n)
	}

	var significand uint64
	var decimalShift, exp, expSign int64
	var fraction, hasSeparator bool
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			if expSign != 0 {
				exp = exp*10 + int64(c-'0')
				if exp > int64(len(s))+19 {
					return 0
				}
			} else if significand < 1e18 {
				significand = significand*10 + uint64(c-'0')
				if fraction {
					decimalShift--
				}
			} else if !fraction {
				decimalShift++
			}
		case c == '_':
			if i == 0 || i+1 == len(s) || s[i-1]-'0' > 9 || s[i+1]-'0' > 9 {
				return 0
			}
			hasSeparator = true
		case c == '.' && !fraction && expSign == 0:
			fraction = true
		case (c == 'e' || c == 'E') && expSign == 0:
			expSign = 1
			if i+1 < len(s) && (s[i+1] == '-' || s[i+1] == '+') {
				i++
				if s[i] == '-' {
					expSign = -1
				}
			}
			if i+1 == len(s) {
				return 0
			}
		default:
			return 0
		}
	}
	if hasSeparator && !fraction && expSign == 0 {
		return 0
	}
	decimalShift += expSign * exp
	if decimalShift <= -19 || decimalShift >= 19 {
		return 0
	}
	for ; decimalShift < 0; decimalShift++ {
		significand /= 10
	}
	for ; decimalShift > 0; decimalShift-- {
		if significand >= 1e18 {
			return 0
		}
		significand *= 10
	}
	if negative && significand <= 1<<63 {
		return -int64(significand)
	}
	if significand > math.MaxInt64 {
		return 0
	}
	return int64(significand)
}

// E到数值 将输入转换为 float64，true 返回 1，无法解析或超出范围时返回 0。
func E到数值(value any) float64 {
	// 仅匹配内置类型。命名类型仍需遵守自定义格式及 JSON 转换规则。
	switch x := value.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 1
		}
		return 0
	case float64:
		// 保留 NaN 经过文本往返后的标准位型。
		if !math.IsNaN(x) {
			return x
		}
	case int:
		return float64(x)
	case int8:
		return float64(x)
	case int16:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case uint:
		return float64(x)
	case uint8:
		return float64(x)
	case uint16:
		return float64(x)
	case uint32:
		return float64(x)
	case uint64:
		return float64(x)
	case uintptr:
		return float64(x)
	case string:
		return 解析数值(x)
	case []byte:
		return 解析数值(string(x))
	case float32:
		// 保留单精度的最短十进制表示，例如 0.1 不能直接扩大为双精度。
		var buf [64]byte
		return 解析数值(string(strconv.AppendFloat(buf[:0], float64(x), 'f', -1, 32)))
	}
	return 解析数值(E到文本(value))
}

// 解析数值 按原有的浮点文本规则解析，溢出和格式错误均返回零。
func 解析数值(s string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return n
}

// E到文本 将值转换成文本。nil 返回空串，字节切片保留原有字节。
// 映射、数组、切片和结构体优先使用紧凑 JSON。实现 fmt.Stringer 的值调用其 String 方法。
func E到文本(value any) string {
	switch x := value.(type) {
	case nil:
		return ""
	case string:
		return x
	case []byte:
		return string(x)
	case float32:
		return strconv.FormatFloat(float64(x), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case uintptr:
		return strconv.FormatUint(uint64(x), 10)
	case fmt.Stringer:
		return fmt.Sprint(x)
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		if b, err := json.Marshal(value); err == nil {
			return string(b)
		}
		return ""
	}
	return fmt.Sprint(value)
}

// E到结构体 使用 JSON 字段名把输入映射到非空目标指针。成功返回 nil。
// 结构体的数值或布尔字段也接受对应的文本，例如将 "28" 赋给 int 字段。
// 非法值或无法编码的输入会返回错误。需要自定义映射规则时可直接使用 encoding/json。
func E到结构体(待转换的参数 any, 结构体指针 any) error {
	dst := reflect.ValueOf(结构体指针)
	if dst.Kind() != reflect.Pointer || dst.IsNil() {
		return fmt.Errorf("目标必须是非空指针")
	}
	b, err := json.Marshal(待转换的参数)
	if err != nil {
		return err
	}
	typ := dst.Elem().Type()
	if typ.Kind() == reflect.Struct {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(b, &fields); err != nil {
			return err
		}
		for key, raw := range fields {
			if len(raw) == 0 || raw[0] != '"' {
				continue
			}
			for i := 0; i < typ.NumField(); i++ {
				f := typ.Field(i)
				name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "" {
					name = f.Name
				}
				if !f.IsExported() || name == "-" || !strings.EqualFold(name, key) || strings.Contains(opts, "string") {
					continue
				}
				switch f.Type.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64, reflect.Bool:
					var text string
					if err := json.Unmarshal(raw, &text); err != nil {
						return err
					}
					fields[key] = json.RawMessage(text)
				}
				break
			}
		}
		if b, err = json.Marshal(fields); err != nil {
			return err
		}
	}
	return json.Unmarshal(b, 结构体指针)
}
