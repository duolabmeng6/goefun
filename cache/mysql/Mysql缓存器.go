package mysql

import (
	_ "github.com/go-sql-driver/mysql"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
	"github.com/duolabmeng6/goefun/v2/internal/sqlcache"
)

// Mysql缓存器 使用 MySQL 的独立缓存表保存 JSON，使用后调用 [Mysql缓存器.Close]。
type Mysql缓存器 struct{ store *sqlcache.Store }

// init 只为本后端登记保留整数的读法。
func init() {
	cachedata.Register(func(c *Mysql缓存器, key string, exact bool) (any, error) { return c.store.Get(key, exact) })
}

// NewMysql缓存器 打开 MySQL 缓存，连接或建表失败时会 panic。需要处理错误时用 [E打开Mysql缓存器]。
func NewMysql缓存器(数据库连接字符串 string) *Mysql缓存器 {
	c, err := E打开Mysql缓存器(数据库连接字符串)
	if err != nil {
		panic(err)
	}
	return c
}

// E打开Mysql缓存器 连接 MySQL 并准备默认的 ecache 表，连接或建表失败返回错误。
func E打开Mysql缓存器(数据库连接字符串 string) (*Mysql缓存器, error) {
	return E打开Mysql缓存表(数据库连接字符串, "")
}

// E打开Mysql缓存表 按连接串和表名打开 MySQL 缓存。使用后调用 [Mysql缓存器.Close]。
//
// 空表名或 ecache 沿用默认表的迁移规则。其他名称限 63 字节，可含中文等字母、数字和下划线，
// 首字符不能是数字。指定的专用表不存在时会建表，已有表只检查列类型和唯一键，不自动修改结构。
func E打开Mysql缓存表(数据库连接字符串, 表名 string) (*Mysql缓存器, error) {
	store, err := sqlcache.OpenMySQLTable(数据库连接字符串, 表名)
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
func (c *Mysql缓存器) Get(key string) (any, error) { return c.store.Get(key, false) }

// Del 删除指定键，未命中也成功。数据库操作失败时返回错误。
func (c *Mysql缓存器) Del(key string) error { return c.store.Del(key) }

// Close 关闭数据库连接池，返回关闭错误。
func (c *Mysql缓存器) Close() error { return c.store.Close() }
