package value

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/legacybytes"
)

// E到字节集 将文本转为原始字节，收到 []byte 时直接返回原切片，nil 返回 nil。
//
// 其他类型若实现 Bytes() []byte 则直接调用该方法，否则映射按 JSON 编码，编码失败返回 nil。
// 数组和切片先逐项转为 int32，各项都在 0 到 255 之间时每项占一个字节，否则尝试按小端序编码整个值。
// 定宽数值保留原位宽，负 int 只保留低八位。空指针和无法编码的值使用默认打印格式。
func E到字节集(value interface{}) []byte {
	switch v := value.(type) {
	case nil, string, []byte:
		return legacybytes.Encode(v)
	case interface{ Bytes() []byte }:
		return v.Bytes()
	}

	r := reflect.ValueOf(value)
	for r.Kind() == reflect.Pointer {
		r = r.Elem()
	}
	switch r.Kind() {
	case reflect.Map:
		b, _ := json.Marshal(value)
		return b
	case reflect.Array, reflect.Slice:
		b := make([]byte, r.Len())
		for i := range b {
			n := int32(E到整数64位(r.Index(i).Interface()))
			if n < 0 || n > math.MaxUint8 {
				return legacybytes.Encode(value)
			}
			b[i] = byte(n)
		}
		return b
	}
	return legacybytes.Encode(value)
}

// littleBits 读取前八个字节的小端位模式，短切片在高位补零，不改写原切片。
func littleBits(b []byte) uint64 {
	var raw [8]byte
	copy(raw[:], b)
	return binary.LittleEndian.Uint64(raw[:])
}

// integerBits 提取内置整数、布尔值及字节切片共用的整数位模式。
func integerBits(value any) (uint64, bool) {
	switch v := value.(type) {
	case nil:
		return 0, true
	case int, int8, int16, int32, int64:
		return uint64(reflect.ValueOf(v).Int()), true
	case uint, uint8, uint16, uint32, uint64:
		return reflect.ValueOf(v).Uint(), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case []byte:
		return littleBits(v), true
	}
	return 0, false
}

// integerBase 识别 0x 和 0X 前缀，其余整数即使有前导零也按十进制解析。
func integerBase(s string) (string, int) {
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:], 16
	}
	return s, 10
}

// E到字节 将值转换为无符号字节。整数超出范围时只保留低八位。
func E到字节(value interface{}) byte {
	if n, ok := integerBits(value); ok {
		return byte(n)
	}
	switch v := value.(type) {
	case float32:
		return byte(uint64(v))
	case float64:
		return byte(uint64(v))
	case interface{ Uint64() uint64 }:
		return byte(v.Uint64())
	}
	s, base := integerBase(E到文本(value))
	if n, err := strconv.ParseUint(s, base, 64); err == nil {
		return byte(n)
	}
	f := E到数值(value)
	if math.IsNaN(f) {
		return 0
	}
	return byte(uint64(f))
}

// E到整数64位 将输入转成 int64，普通浮点数向零截断，无法解析的文本通常返回 0。
//
// 文本支持十进制和带 0x 或 0X 前缀的十六进制。字节切片按小端序读取前八个字节，缺位补零。
func E到整数64位(value interface{}) int64 {
	if n, ok := integerBits(value); ok {
		return int64(n)
	}
	switch v := value.(type) {
	case float32:
		return int64(v)
	case float64:
		return int64(v)
	case interface{ Int64() int64 }:
		return v.Int64()
	}
	s := E到文本(value)
	neg := len(s) != 0 && s[0] == '-'
	if neg || (len(s) != 0 && s[0] == '+') {
		s = s[1:]
	}
	s, base := integerBase(s)
	if n, err := strconv.ParseInt(s, base, 64); err == nil {
		if neg {
			return -n
		}
		return n
	}
	f := E到数值(value)
	if math.IsNaN(f) {
		return 0
	}
	return int64(f)
}

// E到整数 将输入转换为平台相关的 int，普通浮点数向零截断。需要固定位宽时使用 [E到整数64位]。
func E到整数(value interface{}) int {
	return int(E到整数64位(value))
}

// E到数值 将值转换为 float64，无法解析的数值文本通常返回 0，转换不报告错误。
//
// 字节切片按小端序解释为 IEEE 754 双精度浮点数，只读前八个字节，缺位补零。
func E到数值(value interface{}) float64 {
	switch v := value.(type) {
	case nil:
		return 0
	case float32:
		return float64(v)
	case float64:
		return v
	case int, int8, int16, int32, int64:
		return float64(reflect.ValueOf(v).Int())
	case uint, uint8, uint16, uint32, uint64:
		return float64(reflect.ValueOf(v).Uint())
	case []byte:
		return math.Float64frombits(littleBits(v))
	case interface{ Float64() float64 }:
		return v.Float64()
	}
	f, _ := strconv.ParseFloat(E到文本(value), 64)
	return f
}

// E到文本 将值转换为文本。nil 和零值 time.Time 返回空串，字节切片视为原始字符串。
//
// 优先使用值的 String 或 Error 方法。一般复合值按 JSON 编码，编码失败时使用默认打印格式。
func E到文本(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []byte:
		return string(v)
	case int, int8, int16, int32, int64:
		return strconv.FormatInt(reflect.ValueOf(v).Int(), 10)
	case uint, uint8, uint16, uint32, uint64:
		return strconv.FormatUint(reflect.ValueOf(v).Uint(), 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case time.Time:
		if v.IsZero() {
			return ""
		}
		return v.String()
	case *time.Time:
		if v == nil {
			return ""
		}
		return v.String()
	case fmt.Stringer:
		return v.String()
	case error:
		return v.Error()
	}

	r := reflect.ValueOf(value)
	switch r.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		if r.IsNil() {
			return ""
		}
		if r.Kind() == reflect.Pointer {
			return E到文本(r.Elem().Interface())
		}
	case reflect.String:
		return r.String()
	case reflect.Struct:
		// 兼容只在指针上提供 String 和 TimestampNano 方法的时间值。
		if _, ok := value.(interface{ UnixNano() int64 }); ok {
			p := reflect.New(r.Type())
			if stamp, ok := p.Interface().(interface {
				fmt.Stringer
				TimestampNano() int64
			}); ok {
				p.Elem().Set(r)
				return stamp.String()
			}
		}
	}
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(b)
}

// E到Json 将值序列化为紧凑 JSON 文本，编码失败返回空串。
func E到Json(v interface{}) string {
	ujs, _ := json.Marshal(v)
	return string(ujs)
}

// E到Json美化 将值序列化为使用四个空格缩进的 JSON 文本，编码失败返回空串。
func E到Json美化(v interface{}) string {
	ujs, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return ""
	}
	return string(ujs)
}
