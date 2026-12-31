// Package cachedata 保存各后端共用的缓存记录格式。
package cachedata

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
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

// Record 读取已保存的 JSON。DataType 兼容旧文件中的非字符串值。
type Record struct {
	DataType any `json:"DataType"`
	Item
}

// NewItem 将有效期换算为 Unix 秒。超出 int64 时饱和到最近的端点。
func NewItem(value any, seconds int64) Item {
	return Item{Data: value, EndTime: deadline(time.Now().Unix(), seconds)}
}

// 整数记录保留原字段顺序。除字段名、分隔符和末尾大括号外，两个 int64 最多再占 40 字节。
const (
	idPrefix       = `{"DataType":"int64","Data":`
	endField       = `,"EndTime":`
	recordOverhead = len(idPrefix) + len(endField) + 1
)

// Encode 按原字段顺序编码记录并返回同一到期秒，供数据库同步写入到期列。
func Encode(value any, seconds int64) ([]byte, int64, error) {
	item := NewItem(value, seconds)

	if id, ok := value.(int64); ok {
		buf := make([]byte, 0, recordOverhead+40)
		buf = strconv.AppendInt(append(buf, idPrefix...), id, 10)
		buf = strconv.AppendInt(append(buf, endField...), item.EndTime, 10)
		return append(buf, '}'), item.EndTime, nil
	}
	// 生成与 fmt 的 %T 一致的类型名，保留带类型的空指针。
	name := "<nil>"
	if value != nil {
		name = reflect.TypeOf(value).String()
	}
	raw, err := json.Marshal(&struct {
		DataType string
		Item
	}{name, item})
	return raw, item.EndTime, err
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

// Read 从持久化记录还原缓存值，记录已过期时返回 ErrExpired。exact 为真时保留整数精度。
func Read(data []byte, exact bool) (any, error) {
	if v, end, ok := plainInteger(data); ok {
		if exact {
			return Item{v, end}.liveValue()
		}
		return Item{float64(v), end}.liveValue()
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	// 多数相邻的大整数在 float64 中不能区分，检查绝对值达到 2^53 的数字。小数、指数和明确保存为浮点数的值沿用原转换。
	x, isNumber := r.Data.(float64)
	if exact && isNumber && math.Abs(x) >= 1<<53 && r.DataType != "float64" && r.DataType != "float32" {
		// 同名字段以最后一个值为准，即使前一个值是布尔值或 null。
		var v struct{ Data json.RawMessage }
		if json.Unmarshal(data, &v) == nil && !bytes.ContainsAny(v.Data, ".eE") {
			r.Data = json.Number(v.Data)
		}
	}
	return r.liveValue()
}

// liveValue 只在未过期时返回原值。
func (r Item) liveValue() (any, error) {
	if r.Expired() {
		return nil, ErrExpired
	}
	return r.Data, nil
}

// plainInteger 只读取由内置缓存写出的紧凑 int64 数字和到期秒，其余格式走标准库。
func plainInteger(data []byte) (int64, int64, bool) {
	if len(data) < recordOverhead+2 || len(data) > recordOverhead+40 || data[len(data)-1] != '}' || !bytes.HasPrefix(data, []byte(idPrefix)) {
		return 0, 0, false
	}
	value, expiry, ok := bytes.Cut(data[len(idPrefix):len(data)-1], []byte(endField))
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
