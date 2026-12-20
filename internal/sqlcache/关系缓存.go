// Package sqlcache 复用 MySQL 和 SQLite 缓存表的写入与过期逻辑。各后端分别注册自己的驱动。
package sqlcache

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/duolabmeng6/goefun/v3/internal/cachedata"
)

// Store 保存已迁移缓存表的连接池和当前后端的插入更新语句。
type Store struct {
	db     *sql.DB
	upsert string
}

// Open 使用调用方已注册的 mysql 或 sqlite3 驱动打开连接并准备缓存表。使用后由调用方关闭。
func Open(driver, dsn string) (*Store, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	const insert = "INSERT INTO ecache (k,v,end_time) VALUES (?,?,?) "
	var upsert string
	switch driver {
	case "sqlite3":
		// SQLite 内存库按连接隔离。保留单连接，确保读写访问同一个表。
		db.SetMaxOpenConns(1)
		upsert = insert + "ON CONFLICT(k) DO UPDATE SET v=excluded.v,end_time=excluded.end_time"
		err = prepareSQLite(db)
	case "mysql":
		upsert = insert + "ON DUPLICATE KEY UPDATE v=VALUES(v),end_time=VALUES(end_time)"
		err = prepareMySQL(db)
	default:
		err = errors.New("不支持的缓存驱动")
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, upsert: upsert}, nil
}

// write 在独立事务内提交单条写入，兼容关闭自动提交的 MySQL 连接。
func (s *Store) write(query string, args ...any) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(query, args...); err != nil {
		return err
	}
	return tx.Commit()
}

// Set 用一条语句按实际键插入或覆盖记录，同时更新 JSON 和到期秒数。
func (s *Store) Set(key string, value any, seconds int64) error {
	record := cachedata.New(value, seconds)
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.write(s.upsert, key, string(data), record.EndTime)
}

// Get 读取并解码缓存。清除过期记录时同时核对过期时间，保留并发续期的数据。
func (s *Store) Get(key string) (any, error) {
	var data []byte
	// 旧表补列时已有行的到期列为 NULL，读取仍以 JSON 内的到期时间为准。
	var end sql.NullInt64
	err := s.db.QueryRow("SELECT v,end_time FROM ecache WHERE k=? LIMIT 1", key).Scan(&data, &end)
	if err == sql.ErrNoRows {
		return nil, cachedata.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var record cachedata.Record
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	if record.Expired() {
		// 旧记录补列后仍是 NULL。用 IS NULL 限制清理，避免误删已由 Set 续期的记录。
		if end.Valid {
			err = s.write("DELETE FROM ecache WHERE k=? AND end_time=?", key, end.Int64)
		} else {
			err = s.write("DELETE FROM ecache WHERE k=? AND end_time IS NULL", key)
		}
		if err != nil {
			return nil, err
		}
		return nil, cachedata.ErrExpired
	}
	return record.Data, nil
}

// Del 删除键对应的缓存行并返回数据库错误。
func (s *Store) Del(key string) error { return s.write("DELETE FROM ecache WHERE k=?", key) }

// Close 释放连接池资源。
func (s *Store) Close() error { return s.db.Close() }
