// Package cachedata 保存各后端共用的缓存记录格式。
package cachedata

// Record 保存类型、原值及以 Unix 秒表示的到期时间。
type Record struct {
	DataType interface{} `json:"DataType"`
	Data     interface{} `json:"Data"`
	EndTime  int64       `json:"EndTime"`
}
