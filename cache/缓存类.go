// Package cache 提供按秒过期的缓存接口和类型读取方法。
//
// 内存保留 Go 原值，其余后端使用 JSON。需要区分过期和读取错误时请调用具体后端的 Get。
package cache

import (
	"encoding/base64"

	"github.com/duolabmeng6/goefun/v3/convert"
)

// E缓存类 包装缓存后端，提供常用类型的读取方法。
type E缓存类 struct {
	缓存 E缓存接口
}

// New缓存类 包装一个非 nil 的缓存实现。可使用 cache/memory 包的 NewMem缓存器 创建本地缓存，或传入实现 [E缓存接口] 的其他后端。
func New缓存类(缓存 E缓存接口) *E缓存类 {
	return &E缓存类{
		缓存: 缓存,
	}
}

// E设置值 保存值并将有效期秒数传给后端，返回后端的写入错误。
func (c *E缓存类) E设置值(key string, value interface{}, 倒计时秒数 int64) error {
	return c.缓存.Set(key, value, 倒计时秒数)
}

// E取值 返回后端读取的值，忽略读取错误。未命中通常返回 nil。
func (c *E缓存类) E取值(key string) interface{} {
	value, _ := c.缓存.Get(key)
	return value
}

// E删除 删除指定键并返回后端错误。不存在的键是否报错取决于后端。
func (c *E缓存类) E删除(key string) error {
	return c.缓存.Del(key)
}

// Set 把键、值和有效期秒数传给后端，返回写入错误。
func (c *E缓存类) Set(key string, value interface{}, 倒计时秒数 int64) error {
	return c.缓存.Set(key, value, 倒计时秒数)
}

// Get 读取指定键的值，读取出错时返回 nil。需要区分未命中和失败时请直接调用后端。
func (c *E缓存类) Get(key string) interface{} {
	value, err := c.缓存.Get(key)
	if err != nil {
		return nil
	}
	return value
}

// GetString 读取字符串，后端返回错误时得到空串。类型不匹配时也返回空串。
func (c *E缓存类) GetString(key string) string {
	value, err := c.缓存.Get(key)
	if err != nil {
		return ""
	}
	result, _ := value.(string)
	return result
}

// GetInt 将命中的值按 convert 规则转换为 int64。读取失败时返回 0。
func (c *E缓存类) GetInt(key string) int64 {
	value, err := c.缓存.Get(key)
	if err != nil {
		return 0
	}
	return convert.E到整数(value)
}

// GetBool 读取布尔值，后端返回错误时得到 false。类型不匹配时也返回 false。
func (c *E缓存类) GetBool(key string) bool {
	value, err := c.缓存.Get(key)
	if err != nil {
		return false
	}
	result, _ := value.(bool)
	return result
}

// GetFloat 读取 float64 值，后端返回错误时得到 0。类型不匹配时也返回 0。
func (c *E缓存类) GetFloat(key string) float64 {
	value, err := c.缓存.Get(key)
	if err != nil {
		return 0
	}
	result, _ := value.(float64)
	return result
}

// GetBytes 复制缓存中的字节切片或解码 Base64 字符串。读取失败、类型不匹配或编码无效时返回 nil。
func (c *E缓存类) GetBytes(key string) []byte {
	value, err := c.缓存.Get(key)
	if err != nil {
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return append([]byte(nil), v...)
	case string:
		data, err := base64.StdEncoding.DecodeString(v)
		if err == nil {
			return data
		}
	}
	return nil
}

// Del 删除指定键，返回后端的删除错误。
func (c *E缓存类) Del(key string) error {
	return c.缓存.Del(key)
}
