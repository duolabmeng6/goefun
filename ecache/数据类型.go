package ecache

// 缓存接口 定义后端共同的读写与删除操作。
type 缓存接口 interface {

	// Set 保存指定键值，倒计时按秒计算。
	Set(key string, value interface{}, 倒计时秒数 int64) error

	// Get 读取键，缺失或过期时返回错误。
	Get(key string) (interface{}, error)

	// Del 删除指定键并返回操作错误。
	Del(key string) error
}

// 缓存数据 保存类型、原值及以 Unix 秒表示的到期时间。
type 缓存数据 struct {
	DataType interface{} `json:"DataType"`
	Data     interface{} `json:"Data"`
	EndTime  int64       `json:"EndTime"`
}
