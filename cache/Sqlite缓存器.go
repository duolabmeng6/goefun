package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/duolabmeng6/goefun/v3/datetime"
)

// Sqlite缓存器 使用 SQLite 的 cache 表保存 JSON。
type Sqlite缓存器 struct {
	互斥锁 sync.Mutex
	db  *gorm.DB
}

type cacheTable struct {
	// 设置 Key 为主键 唯一索引 字段为 `k`
	Key string `gorm:"primaryKey;uniqueIndex;column:k"`
	// 设置 Value 字段为 `v`
	Value   string `gorm:"column:v"`
	EndTime int64
}

// TableName 指定 MySQL 与 SQLite 缓存实现使用的表名 cache。
func (cacheTable) TableName() string {
	return "ecache"
}

// NewSqlite缓存器 打开 SQLite 数据库并尝试创建缓存表。可传 :memory: 创建临时库。连接失败会 panic，自动迁移错误未返回。
func NewSqlite缓存器(缓存数据库路径 string) *Sqlite缓存器 {
	db, err := gorm.Open(sqlite.Open(缓存数据库路径), &gorm.Config{})
	//gorm 关闭日志
	db.Logger = db.Logger.LogMode(0)
	//内存模式
	//db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}
	// 自动迁移 schema
	db.AutoMigrate(&cacheTable{})
	return &Sqlite缓存器{
		互斥锁: sync.Mutex{},
		db:  db,
	}
}

// Set 把值和按秒计算的到期时间编码为 JSON 并尝试写入。序列化与数据库错误会被忽略，同名更新后应回读核实。
func (fc *Sqlite缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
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
	fc.db.Where("k = ?", key).First(&cache)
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

// Get 读取 JSON 格式的缓存值。不存在、解析出错或已过期时返回错误，查询错误可能表现为未命中。
func (fc *Sqlite缓存器) Get(key string) (interface{}, error) {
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
		fc.db.Delete(&cacheTable{}, "key = ?", key)

		return nil, errors.New("缓存已过期")
	}

	return 缓存数据.Data, nil
}

// Del 尝试删除指定键。底层删除错误会被忽略，当前总是返回 nil。
func (fc *Sqlite缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 删除数据库中的key
	fc.db.Delete(&cacheTable{}, "k = ?", key)

	return nil
}
