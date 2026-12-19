package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/duolabmeng6/goefun/v3/datetime"
)

// Mysql缓存器 将记录存放在 MySQL 的 cache 表。
type Mysql缓存器 struct {
	互斥锁 sync.Mutex
	db  *gorm.DB
}

// NewMysql缓存器 连接 MySQL 并尝试迁移缓存表，连接失败会 panic。调用前请确认目标库、权限和表结构。
func NewMysql缓存器(数据库连接字符串 string) *Mysql缓存器 {
	db, err := gorm.Open(mysql.Open(数据库连接字符串), &gorm.Config{})

	//gorm 关闭日志
	db.Logger = db.Logger.LogMode(0)
	if err != nil {
		panic("failed to connect database")
	}
	// 自动迁移 schema
	db.AutoMigrate(&cacheTable{})
	return &Mysql缓存器{
		互斥锁: sync.Mutex{},
		db:  db,
	}
}

// Set 尝试把值和按秒计算的到期时间写为 JSON。实现使用固定键判断更新分支，可能写入其他记录，且不会返回数据库或编码错误。
func (fc *Mysql缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	缓存数据 := &缓存数据{
		DataType: fmt.Sprintf("%T", value),
		Data:     value,
		EndTime:  datetime.E取时间戳() + 倒计时秒数,
	}
	内容, _ := json.Marshal(缓存数据)
	// 如果key存在则更新
	var cache cacheTable
	fc.db.Where("k = ?", "jinzhu").First(&cache)
	if cache.Key != "" {
		fc.db.Model(&cache).Update("value", string(内容))
		fc.db.Model(&cache).Update("endTime", 缓存数据.EndTime)
		return nil
	} else {
		fc.db.Create(&cacheTable{Key: key,
			Value:   string(内容),
			EndTime: 缓存数据.EndTime})
	}

	return nil
}

// Get 读取指定键并解码 JSON，过期时尝试删除。未命中、解析失败或已过期时返回错误，数据库错误可能表现为未命中。
func (fc *Mysql缓存器) Get(key string) (interface{}, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 查询数据库中的key
	var cache cacheTable
	fc.db.Where("k = ?", key).First(&cache)

	if cache.Key == "" {
		return nil, errors.New("缓存不存在")
	}
	内容 := []byte(cache.Value)
	缓存数据 := &缓存数据{}
	err := json.Unmarshal(内容, 缓存数据)
	if err != nil {
		return nil, err
	}
	//检查 缓存数据.EndTime 是否过期
	if 缓存数据.EndTime < datetime.E取时间戳() {
		fc.db.Delete(&cacheTable{}, "k = ?", key)

		return nil, errors.New("缓存已过期")
	}

	return 缓存数据.Data, nil
}

// Del 尝试删除指定键，忽略数据库错误并返回 nil。
func (fc *Mysql缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 删除数据库中的key
	fc.db.Delete(&cacheTable{}, "k = ?", key)

	return nil
}
