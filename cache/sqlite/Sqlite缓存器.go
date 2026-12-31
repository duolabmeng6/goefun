package sqlite

import (
	_ "github.com/mattn/go-sqlite3"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
	"github.com/duolabmeng6/goefun/v2/internal/sqlcache"
)

// Sqlite缓存器 使用 SQLite 的 ecache 表保存 JSON，使用后调用 [Sqlite缓存器.Close]。
type Sqlite缓存器 struct{ store *sqlcache.Store }

// init 只为本后端登记保留整数的读法。
func init() {
	cachedata.Register(func(c *Sqlite缓存器, key string, exact bool) (any, error) { return c.store.Get(key, exact) })
}

// NewSqlite缓存器 打开 SQLite 缓存，连接或建表失败时会 panic。需要处理错误时用 [E打开Sqlite缓存器]。
func NewSqlite缓存器(缓存数据库路径 string) *Sqlite缓存器 {
	c, err := E打开Sqlite缓存器(缓存数据库路径)
	if err != nil {
		panic(err)
	}
	return c
}

// E打开Sqlite缓存器 连接 SQLite 并准备缓存表，连接或建表失败返回错误。
func E打开Sqlite缓存器(缓存数据库路径 string) (*Sqlite缓存器, error) {
	store, err := sqlcache.Open("sqlite3", 缓存数据库路径)
	if err != nil {
		return nil, err
	}
	return &Sqlite缓存器{store: store}, nil
}

// Set 把值和有效期秒数写入指定键。同名更新，编码或写入失败返回错误。
func (c *Sqlite缓存器) Set(key string, value any, 倒计时秒数 int64) error {
	return c.store.Set(key, value, 倒计时秒数)
}

// Get 解码指定键的 JSON 值。读库失败、未命中、过期或数据损坏时返回错误。
func (c *Sqlite缓存器) Get(key string) (any, error) { return c.store.Get(key, false) }

// Del 删除指定键，未命中也成功。数据库操作失败时返回错误。
func (c *Sqlite缓存器) Del(key string) error { return c.store.Del(key) }

// Close 关闭数据库连接池，返回关闭错误。
func (c *Sqlite缓存器) Close() error { return c.store.Close() }
