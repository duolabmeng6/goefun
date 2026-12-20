package cache

// E缓存接口 定义后端共同的读写与删除操作。
//
// 与 [E缓存管理器] 配合时，未命中可返回 [ErrNotFound]，也可实现 IsMiss(error) bool
// 识别后端自己的错误。有效期有上限的后端可实现 SetForever(string, any) error 处理不限时写入。
type E缓存接口 interface {

	// Set 保存指定键值，倒计时按秒计算。
	Set(key string, value interface{}, 倒计时秒数 int64) error

	// Get 读取键，缺失或过期时返回错误。
	Get(key string) (interface{}, error)

	// Del 删除指定键并返回操作错误。
	Del(key string) error
}
