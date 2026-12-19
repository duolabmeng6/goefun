// Package sqlcache 复用 MySQL 和 SQLite 后端的表结构、写入与过期逻辑。驱动由调用方传入。
package sqlcache

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"

	"github.com/duolabmeng6/goefun/v3/internal/cachedata"
)

// Store 保存已迁移缓存表的连接池。
type Store struct{ db *gorm.DB }

type row struct {
	Key     string `gorm:"primaryKey;column:k"`
	Value   string `gorm:"column:v"`
	EndTime int64  `gorm:"column:end_time"`
}

// TableName 保留已有数据库的表名。
func (row) TableName() string { return "ecache" }

// Open 使用传入的数据库驱动打开连接并创建或迁移缓存表。使用后由调用方关闭。
func Open(driver gorm.Dialector) (*Store, error) {
	db, err := gorm.Open(driver, &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	// SQLite 的 :memory: 数据库按连接隔离，固定一条连接避免读到不同的库。
	if driver.Name() == "sqlite" {
		pool.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&row{}); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Set 用一条语句按实际键插入或覆盖记录，同时更新 JSON 和到期秒数。
func (s *Store) Set(key string, value any, seconds int64) error {
	record := cachedata.Record{DataType: fmt.Sprintf("%T", value), Data: value, EndTime: time.Now().Unix() + seconds}
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "k"}},
		DoUpdates: clause.AssignmentColumns([]string{"v", "end_time"}),
	}).Create(&row{Key: key, Value: string(data), EndTime: record.EndTime}).Error
}

// Get 读取并解码缓存。清除过期记录时同时核对过期时间，保留并发续期的数据。
func (s *Store) Get(key string) (any, error) {
	var r row
	if err := s.db.Where("k = ?", key).Take(&r).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("缓存不存在")
		}
		return nil, err
	}
	var record cachedata.Record
	if err := json.Unmarshal([]byte(r.Value), &record); err != nil {
		return nil, err
	}
	if record.EndTime < time.Now().Unix() {
		if err := s.db.Where("k = ? AND end_time = ?", key, r.EndTime).Delete(&row{}).Error; err != nil {
			return nil, err
		}
		return nil, errors.New("缓存已过期")
	}
	return record.Data, nil
}

// Del 删除键对应的缓存行并返回数据库错误。
func (s *Store) Del(key string) error { return s.db.Where("k = ?", key).Delete(&row{}).Error }

// Close 释放连接池资源。
func (s *Store) Close() error {
	pool, err := s.db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}
