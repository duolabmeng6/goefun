// Package sqlcache 复用关系数据库的缓存记录、读写和过期清理逻辑。各后端自行选择驱动。
package sqlcache

import (
	"database/sql"
	"errors"
	"sync"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
)

// Store 保存连接池和打开时按数据库方言、表名生成的五条命令。
type Store struct {
	db     *sql.DB
	driver string

	upsert, read, remove, expire, expireNull command
}

// command 保存参数化语句。SQLite 在首次绑定小参数时预编译，连接关闭时释放。
type command struct {
	query string
	once  sync.Once
	stmt  *sql.Stmt
}

// prepare 仅对 SQLite 复用语句。首次预编译失败后沿用直接执行，仍可在表恢复后重试。
func (s *Store) prepare(c *command, args ...any) *sql.Stmt {
	if s.driver != "sqlite3" {
		return nil
	}
	// 驱动在下次绑定或语句释放时才清除参数。大键和大记录改用一次性语句。
	remaining := 4096
	for _, arg := range args {
		v, _ := arg.(string)
		remaining -= len(v)
		if remaining < 0 {
			return nil
		}
	}
	c.once.Do(func() { c.stmt, _ = s.db.Prepare(c.query) })
	return c.stmt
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
		db:         db,
		driver:     driver,
		upsert:     command{query: "INSERT INTO " + table + " (k,v,end_time) VALUES " + values + " " + update},
		read:       command{query: "SELECT v,end_time FROM " + table + " WHERE k=" + key + " LIMIT 1"},
		remove:     command{query: remove},
		expire:     command{query: remove + " AND end_time=" + end},
		expireNull: command{query: remove + " AND end_time IS NULL"},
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
func (s *Store) write(c *command, args ...any) error {
	if s.driver == "postgres" {
		_, err := s.db.Exec(c.query, args...)
		return err
	}
	// 事务会独占 SQLite 的唯一连接，必须在 Begin 之前准备。
	stmt := s.prepare(c, args...)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if stmt != nil {
		_, err = tx.Stmt(stmt).Exec(args...)
	} else {
		_, err = tx.Exec(c.query, args...)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Set 用一条语句按实际键插入或覆盖记录，同时更新 JSON 和到期秒数。
func (s *Store) Set(key string, value any, seconds int64) error {
	data, end, err := cachedata.Encode(value, seconds)
	if err != nil {
		return err
	}
	return s.write(&s.upsert, key, string(data), end)
}

// Get 读取并解码缓存。exact 为真时保留顶层整数。清除过期记录时核对过期时间，保留并发续期的数据。
func (s *Store) Get(key string, exact bool) (any, error) {
	var data []byte
	// 旧表补列时已有行的到期列为 NULL，读取仍以 JSON 内的到期时间为准。
	var end sql.NullInt64
	var row *sql.Row
	if stmt := s.prepare(&s.read, key); stmt != nil {
		row = stmt.QueryRow(key)
	} else {
		row = s.db.QueryRow(s.read.query, key)
	}
	err := row.Scan(&data, &end)
	if err == sql.ErrNoRows {
		return nil, cachedata.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	v, err := cachedata.Read(data, exact)
	if err == cachedata.ErrExpired {
		// 旧记录补列后仍是 NULL。用 IS NULL 限制清理，避免误删已由 Set 续期的记录。
		if end.Valid {
			err = s.write(&s.expire, key, end.Int64)
		} else {
			err = s.write(&s.expireNull, key)
		}
		if err != nil {
			return nil, err
		}
		return nil, cachedata.ErrExpired
	}
	return v, err
}

// Del 删除键对应的缓存行并返回数据库错误。
func (s *Store) Del(key string) error { return s.write(&s.remove, key) }

// Close 释放连接池资源。
func (s *Store) Close() error { return s.db.Close() }
