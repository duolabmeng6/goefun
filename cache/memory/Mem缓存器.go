package memory

import (
	"errors"
	"fmt"
	"sync"

	"github.com/duolabmeng6/goefun/v3/datetime"
	"github.com/duolabmeng6/goefun/v3/internal/cachedata"
)

// Mem缓存器 保存当前进程内的 Go 值。
type Mem缓存器 struct {
	互斥锁  sync.Mutex
	储存容器 map[string]*cachedata.Record
}

// NewMem缓存器 创建进程内独立的空缓存。各操作由同一实例的互斥锁保护。
func NewMem缓存器() *Mem缓存器 {
	return &Mem缓存器{
		互斥锁:  sync.Mutex{},
		储存容器: make(map[string]*cachedata.Record),
	}
}

// Set 在内存中保存原值及按秒计算的到期时间。同名键会覆盖，切片和映射不会被复制。
func (fc *Mem缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	缓存数据 := &cachedata.Record{
		DataType: fmt.Sprintf("%T", value),
		Data:     value,
		EndTime:  datetime.E取时间戳() + 倒计时秒数,
	}

	fc.储存容器[key] = 缓存数据

	return nil
}

// Get 读取原始 Go 值，未命中或已过期时返回错误。当前秒数超过到期秒数时才删除记录。
func (fc *Mem缓存器) Get(key string) (interface{}, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	缓存数据 := fc.储存容器[key]
	if 缓存数据 == nil {
		return nil, errors.New("缓存不存在")
	}
	if 缓存数据.EndTime < datetime.E取时间戳() {
		delete(fc.储存容器, key)
		return nil, errors.New("缓存已过期")
	}

	return 缓存数据.Data, nil
}

// Del 从内存移除键，键不存在时也返回 nil。
func (fc *Mem缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	delete(fc.储存容器, key)
	return nil
}
