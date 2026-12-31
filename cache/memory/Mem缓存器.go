package memory

import (
	"sync"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
)

// Mem缓存器 保存当前进程内的 Go 值。
type Mem缓存器 struct {
	互斥锁  sync.RWMutex
	储存容器 map[string]cachedata.Item
}

// NewMem缓存器 创建进程内独立的空缓存。各操作由同一实例的读写锁保护。
func NewMem缓存器() *Mem缓存器 {
	return &Mem缓存器{}
}

// Set 在内存中保存原值及按秒计算的到期时间。同名键会覆盖，切片和映射不会被复制。
func (fc *Mem缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	if fc.储存容器 == nil {
		fc.储存容器 = make(map[string]cachedata.Item)
	}
	fc.储存容器[key] = cachedata.NewItem(value, 倒计时秒数)

	return nil
}

// Get 读取原始 Go 值，未命中或已过期时返回错误。当前秒数超过到期秒数时才删除记录。
func (fc *Mem缓存器) Get(key string) (interface{}, error) {
	fc.互斥锁.RLock()
	item, found := fc.储存容器[key]
	expired := found && item.Expired()
	fc.互斥锁.RUnlock()
	if expired {
		// 换锁期间可能已经续存或删除，必须再检查当前值。
		fc.互斥锁.Lock()
		defer fc.互斥锁.Unlock()
		item, found = fc.储存容器[key]
		if found && item.Expired() {
			delete(fc.储存容器, key)
			return nil, cachedata.ErrExpired
		}
	}
	if !found {
		return nil, cachedata.ErrNotFound
	}
	return item.Data, nil
}

// Del 从内存移除键，键不存在时也返回 nil。
func (fc *Mem缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	delete(fc.储存容器, key)
	return nil
}
