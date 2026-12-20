package mysql

import (
	_ "github.com/go-sql-driver/mysql"

	"github.com/duolabmeng6/goefun/v3/internal/sqlcache"
)

// Mysql缓存器 使用 MySQL 的 ecache 表保存 JSON，使用后调用 [Mysql缓存器.Close]。
type Mysql缓存器 struct{ store *sqlcache.Store }

// NewMysql缓存器 打开 MySQL 缓存，连接或建表失败时会 panic。需要处理错误时用 [E打开Mysql缓存器]。
func NewMysql缓存器(数据库连接字符串 string) *Mysql缓存器 {
	c, err := E打开Mysql缓存器(数据库连接字符串)
	if err != nil {
		panic(err)
	}
	return c
}

// E打开Mysql缓存器 连接 MySQL 并准备缓存表，连接或建表失败返回错误。
func E打开Mysql缓存器(数据库连接字符串 string) (*Mysql缓存器, error) {
	store, err := sqlcache.Open("mysql", 数据库连接字符串)
	if err != nil {
		return nil, err
	}
	return &Mysql缓存器{store: store}, nil
}

// Set 把值和有效期秒数写入指定键。同名更新，编码或写入失败返回错误。
func (c *Mysql缓存器) Set(key string, value any, 倒计时秒数 int64) error {
	return c.store.Set(key, value, 倒计时秒数)
}

// Get 解码指定键的 JSON 值。读库失败、未命中、过期或数据损坏时返回错误。
func (c *Mysql缓存器) Get(key string) (any, error) { return c.store.Get(key) }

// Del 删除指定键，未命中也成功。数据库操作失败时返回错误。
func (c *Mysql缓存器) Del(key string) error { return c.store.Del(key) }

// Close 关闭数据库连接池，返回关闭错误。
func (c *Mysql缓存器) Close() error { return c.store.Close() }
