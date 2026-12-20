// Package cachedata 保存各后端共用的缓存记录格式。
package cachedata

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrNotFound 表示键不存在。
var ErrNotFound = errors.New("缓存不存在")

// ErrExpired 表示读取时记录已过期。
var ErrExpired = errors.New("缓存已过期")

// Record 保存类型、原值及以 Unix 秒表示的到期时间。
type Record struct {
	DataType interface{} `json:"DataType"`
	Data     interface{} `json:"Data"`
	EndTime  int64       `json:"EndTime"`
}

// New 记录写入时的类型和值，将有效期换算为 Unix 秒。超出 int64 范围时饱和到最近的端点。
func New(value any, seconds int64) *Record {
	return &Record{DataType: fmt.Sprintf("%T", value), Data: value, EndTime: deadline(time.Now().Unix(), seconds)}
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
func (r *Record) Expired() bool { return r.EndTime < time.Now().Unix() }
