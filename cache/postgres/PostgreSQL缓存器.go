// Package postgres 使用应用提供的 [database/sql.DB] 在 PostgreSQL 中保存 JSON 缓存。
// 驱动、连接参数及连接池生命周期由应用管理。本包不注册驱动。
package postgres

import (
	"database/sql"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
	"github.com/duolabmeng6/goefun/v2/internal/sqlcache"
)

// PostgreSQL缓存器 使用独立的缓存表，可注册到 cache 包的缓存管理器。
type PostgreSQL缓存器 struct{ store *sqlcache.Store }

// init 只为本后端登记保留整数的读法。
func init() {
	cachedata.Register(func(c *PostgreSQL缓存器, key string, exact bool) (any, error) { return c.store.Get(key, exact) })
}

// E打开PostgreSQL缓存器 检查缓存表，缺少时尝试创建。连接池须由调用方打开并关闭。
//
// 表名为空时使用 ecache。名称区分大小写，限 63 字节，可含中文等字母、数字和下划线，
// 首字符不能是数字。表位于连接的当前搜索路径，应为缓存专用，键列 k 需要唯一约束。
func E打开PostgreSQL缓存器(连接池 *sql.DB, 表名 string) (*PostgreSQL缓存器, error) {
	store, err := sqlcache.UsePostgres(连接池, 表名)
	if err != nil {
		return nil, err
	}
	return &PostgreSQL缓存器{store: store}, nil
}

// Set 以 JSON 写入键值，按秒计算有效期。覆盖同名键时一并更新到期时间，返回编码或写入错误。
func (c *PostgreSQL缓存器) Set(key string, value any, 倒计时秒数 int64) error {
	return c.store.Set(key, value, 倒计时秒数)
}

// Get 读取并解码键值，过期时按原到期时间清理。未命中、过期、解码或数据库操作失败时返回错误。
func (c *PostgreSQL缓存器) Get(key string) (any, error) { return c.store.Get(key, false) }

// Del 删除键，键已不存在时也返回 nil。数据库操作失败时返回错误。
func (c *PostgreSQL缓存器) Del(key string) error { return c.store.Del(key) }
