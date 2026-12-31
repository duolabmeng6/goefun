// Package cachedata 保存各后端共用的缓存记录格式。
package cachedata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"
)

// ErrNotFound 表示键不存在。
var ErrNotFound = errors.New("缓存不存在")

// ErrExpired 表示读取时记录已过期。
var ErrExpired = errors.New("缓存已过期")

// Item 保存原值和以 Unix 秒表示的到期时间，内存缓存只需这两项。
type Item struct {
	Data    any   `json:"Data"`
	EndTime int64 `json:"EndTime"`
}

// Record 在持久化时补充类型名，保留已有 JSON 字段及顺序。
type Record struct {
	DataType any `json:"DataType"`
	Item
}

// NewItem 将有效期换算为 Unix 秒。超出 int64 时饱和到最近的端点。
func NewItem(value any, seconds int64) Item {
	return Item{Data: value, EndTime: deadline(time.Now().Unix(), seconds)}
}

// New 构造包含原始 Go 类型名的持久化记录。
func New(value any, seconds int64) *Record {
	return &Record{DataType: fmt.Sprintf("%T", value), Item: NewItem(value, seconds)}
}

// deadline 先检查加法边界，避免超长有效期回绕成过期时间。
func deadline(now, seconds int64) int64 {
	if seconds > 0 && now > math.MaxInt64-seconds {
		return math.MaxInt64
	}
	if seconds < 0 && now < math.MinInt64-seconds {
		return math.MinInt64
	}
	return now + seconds
}

// Expired 报告是否已过记录的最后有效秒，保留到期当秒仍可读取的约定。
func (r Item) Expired() bool { return r.EndTime < time.Now().Unix() }

// Decode 解析内置缓存记录。精确读取整数时，只在数字可能丢失精度的情况下保留原文。
func Decode(data []byte, exact bool) (Record, error) {
	var r Record
	if v, end, ok := plainInteger(data); ok {
		r.DataType = "int64"
		r.EndTime = end
		if exact {
			r.Data = v
		} else {
			r.Data = float64(v)
		}
		return r, nil
	}
	err := json.Unmarshal(data, &r)
	// 多数相邻的大整数在 float64 中不能区分，检查绝对值达到 2^53 的数字。小数、指数和明确保存为浮点数的值沿用原转换。
	x, isNumber := r.Data.(float64)
	if exact && err == nil && isNumber && math.Abs(x) >= 1<<53 && r.DataType != "float64" && r.DataType != "float32" {
		// 同名字段以最后一个值为准，即使前一个值是布尔值或 null。
		var v struct{ Data json.RawMessage }
		if json.Unmarshal(data, &v) == nil && !bytes.ContainsAny(v.Data, ".eE") {
			r.Data = json.Number(v.Data)
		}
	}
	return r, err
}

// plainInteger 只读取由内置缓存写出的紧凑 int64 数字和到期秒，其余格式走标准库。
func plainInteger(data []byte) (int64, int64, bool) {
	const prefix = `{"DataType":"int64","Data":`
	const separator = `,"EndTime":`
	// 两个 int64 的十进制表示各占 1 到 20 个字节，末尾还有一个右花括号。
	const fixed = len(prefix) + len(separator) + 1
	if len(data) < fixed+2 || len(data) > fixed+40 || data[len(data)-1] != '}' || !bytes.HasPrefix(data, []byte(prefix)) {
		return 0, 0, false
	}
	value, expiry, ok := bytes.Cut(data[len(prefix):len(data)-1], []byte(separator))
	if !ok {
		return 0, 0, false
	}
	v, ok := decimal(value)
	if !ok {
		return 0, 0, false
	}
	end, ok := decimal(expiry)
	return v, end, ok
}

// decimal 只接受合法且不溢出的十进制整数。
func decimal(x []byte) (int64, bool) {
	// 不接受前导加号和多余的零，负零交给标准库保留浮点符号位。
	if len(x) == 0 || x[0] == '+' || len(x) > 1 && (x[0] == '0' || x[0] == '-' && x[1] == '0') {
		return 0, false
	}
	v, err := strconv.ParseInt(string(x), 10, 64)
	return v, err == nil
}
