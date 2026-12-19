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

// E到整数 将整数、十进制文本、浮点数或逻辑值转换为 int64。小数向零截断。
// 无效文本和超出 int64 范围的值返回 0，true 返回 1。
func E到整数(value any) int64 {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return 0
		}
		return int64(v.Uint())
	case reflect.Bool:
		if v.Bool() {
			return 1
		}
		return 0
	}
	s := strings.TrimSpace(E到文本(value))
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if !strings.ContainsAny(s, ".eE") {
		return 0
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || n < math.MinInt64 || n >= 1<<63 {
		return 0
	}
	return int64(n)
}

// E到数值 将输入转换为 float64，true 返回 1，无法解析或超出范围时返回 0。
func E到数值(value any) float64 {
	if b, ok := value.(bool); ok && b {
		return 1
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(E到文本(value)), 64)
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
