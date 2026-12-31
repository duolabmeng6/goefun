// Package sqlcache 复用关系数据库的缓存记录、读写和过期清理逻辑。各后端自行选择驱动。
package sqlcache

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
)

// Store 保存连接池和在打开时根据数据库方言、表名生成的参数化语句。
type Store struct {
	db             *sql.DB
	upsert         string
	read           string
	remove         string
	expire         string
	expireNull     string
	implicitCommit bool
}

// newStore 只接收已校验的表名。键、JSON 和过期时间始终使用绑定参数。
func newStore(db *sql.DB, driver, table string) *Store {
	key, end, values := "?", "?", "(?,?,?)"
	if driver == "postgres" {
		key, end, values = "$1", "$2", "($1,$2,$3)"
	}
	update := "ON CONFLICT(k) DO UPDATE SET v=excluded.v,end_time=excluded.end_time"
	if driver == "mysql" {
		update = "ON DUPLICATE KEY UPDATE v=VALUES(v),end_time=VALUES(end_time)"
	}
	remove := "DELETE FROM " + table + " WHERE k=" + key
	return &Store{
		db:             db,
		upsert:         "INSERT INTO " + table + " (k,v,end_time) VALUES " + values + " " + update,
		read:           "SELECT v,end_time FROM " + table + " WHERE k=" + key + " LIMIT 1",
		remove:         remove,
		expire:         remove + " AND end_time=" + end,
		expireNull:     remove + " AND end_time IS NULL",
		implicitCommit: driver == "postgres",
	}
}

// Open 使用调用方已注册的 mysql 或 sqlite3 驱动打开连接并准备缓存表。使用后由调用方关闭。
func Open(driver, dsn string) (*Store, error) {
	return openTable(driver, dsn, "ecache")
}

// OpenMySQLTable 校验指定表名并打开 MySQL。空表名使用旧的 ecache 表及迁移规则。
func OpenMySQLTable(dsn, name string) (*Store, error) {
	name, err := tableName(name)
	if err != nil {
		return nil, err
	}
	return openTable("mysql", dsn, name)
}

// openTable 按驱动准备缓存表。失败时关闭本次新建的连接池。
func openTable(driver, dsn, name string) (*Store, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	table := "ecache"
	switch driver {
	case "sqlite3":
		// SQLite 内存库按连接隔离。保留单连接，确保读写访问同一个表。
		db.SetMaxOpenConns(1)
		err = prepareSQLite(db)
	case "mysql":
		if name == "ecache" {
			err = prepareMySQL(db)
		} else {
			table = "`" + name + "`"
			err = prepareNamedMySQL(db, name, table)
		}
	default:
		err = errors.New("不支持的缓存驱动")
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return newStore(db, driver, table), nil
}

// write 由 PostgreSQL 隐式提交单条语句，其他后端保留独立事务以兼容关闭自动提交的连接。
func (s *Store) write(query string, args ...any) error {
	if s.implicitCommit {
		_, err := s.db.Exec(query, args...)
		return err
	}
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

// Get 读取并解码缓存。exact 为真时保留顶层整数。清除过期记录时核对过期时间，保留并发续期的数据。
func (s *Store) Get(key string, exact bool) (any, error) {
	var data []byte
	// 旧表补列时已有行的到期列为 NULL，读取仍以 JSON 内的到期时间为准。
	var end sql.NullInt64
	err := s.db.QueryRow(s.read, key).Scan(&data, &end)
	if err == sql.ErrNoRows {
		return nil, cachedata.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	record, err := cachedata.Decode(data, exact)
	if err != nil {
		return nil, err
	}
	if record.Expired() {
		// 旧记录补列后仍是 NULL。用 IS NULL 限制清理，避免误删已由 Set 续期的记录。
		if end.Valid {
			err = s.write(s.expire, key, end.Int64)
		} else {
			err = s.write(s.expireNull, key)
		}
		if err != nil {
			return nil, err
		}
		return nil, cachedata.ErrExpired
	}
	return record.Data, nil
}

// Del 删除键对应的缓存行并返回数据库错误。
func (s *Store) Del(key string) error { return s.write(s.remove, key) }

// Close 释放连接池资源。
func (s *Store) Close() error { return s.db.Close() }
