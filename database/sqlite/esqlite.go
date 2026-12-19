// Package sqlite 使用 GORM 操作文件或内存中的 SQLite 数据库。
package sqlite

import (
	"errors"
	"fmt"
	"sync"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ESqliteI 定义 SQLite 的打开、关闭、执行、查询与事务操作。
type ESqliteI interface {

	// E打开数据库 打开指定文件或返回错误。
	E打开数据库(数据库文件 string) error

	// E打开内存数据库 打开仅在当前连接中保留数据的数据库。
	E打开内存数据库() error

	// E关闭数据库 关闭已打开的数据库。
	E关闭数据库() error

	// E执行SQL 执行无需读取结果的 SQL 语句。
	E执行SQL(命令 string) error

	// E执行查询SQL 按行返回以列名为键的查询结果。
	E执行查询SQL(命令 string) ([]map[string]interface{}, error)

	// E执行事务 以回调返回的错误决定事务是否回滚。
	E执行事务(f func(tx *gorm.DB) error) error
}

// ESqlite 管理一组数据库连接。用 [NewESqlite] 创建后选择存储方式。使用后不要复制实例。
type ESqlite struct {
	ESqliteI
	mu sync.Mutex
	db *gorm.DB
}

// NewESqlite 创建尚未打开数据库的实例。先调用 [ESqlite.E打开数据库] 或 [ESqlite.E打开内存数据库]，成功后再安排关闭。
func NewESqlite() *ESqlite { return &ESqlite{} }

// E打开数据库 打开指定路径的 SQLite 数据库。文件不存在时尝试创建，失败时返回错误。重新打开前请先关闭已有连接。
func (e *ESqlite) E打开数据库(数据库文件 string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.db != nil {
		return errors.New("数据库已打开")
	}
	db, err := gorm.Open(sqlite.Open(数据库文件), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return fmt.Errorf("无法打开数据库: %w", err)
	}
	if 数据库文件 == ":memory:" {
		pool, err := db.DB()
		if err != nil {
			return err
		}
		pool.SetMaxOpenConns(1)
	}
	e.db = db
	return nil
}

// E打开内存数据库 打开实例独享的临时数据库。不同连接的 :memory: 互相隔离，因此只使用一条连接。关闭后数据丢失。
func (e *ESqlite) E打开内存数据库() error {
	return e.E打开数据库(":memory:")
}

// E关闭数据库 关闭底层连接池并返回关闭错误。尚未打开或已经关闭时返回 nil。
func (e *ESqlite) E关闭数据库() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.db == nil {
		return nil
	}
	pool, err := e.db.DB()
	if err != nil {
		return err
	}
	e.db = nil
	return pool.Close()
}

// current 取得当前连接池。在用户事务回调期间不持有状态锁。
func (e *ESqlite) current() (*gorm.DB, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.db == nil {
		return nil, errors.New("数据库未打开")
	}
	return e.db, nil
}

// E执行SQL 执行一条建表或写入等无需读取结果集的语句，失败时返回错误。此接口直接使用 SQL 文本，不能拼接外部输入。
func (e *ESqlite) E执行SQL(命令 string) error {
	db, err := e.current()
	if err != nil {
		return err
	}
	result := db.Exec(命令)
	if result.Error != nil {
		return fmt.Errorf("执行SQL失败: %w", result.Error)
	}
	return nil
}

// E执行查询SQL 执行查询，将每行按列名映射为文本。无匹配行时返回空切片。
//
// 字节切片按字符串转换，其他值按默认格式输出，SQL NULL 表示为字符串 <nil>。重复列名会覆盖之前的值。查询、扫描或读取出错时返回错误。
func (e *ESqlite) E执行查询SQL(命令 string) ([]map[string]interface{}, error) {
	db, err := e.current()
	if err != nil {
		return nil, err
	}
	rows, err := db.Raw(命令).Rows()
	if err != nil {
		return nil, fmt.Errorf("执行查询SQL失败: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("获取列名失败: %w", err)
	}

	values := make([]interface{}, len(columns))
	scanArgs := make([]interface{}, len(values))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	results := []map[string]interface{}{}
	for rows.Next() {
		err = rows.Scan(scanArgs...)
		if err != nil {
			return nil, fmt.Errorf("扫描行失败: %w", err)
		}

		resultMap := make(map[string]any, len(columns))
		for i, key := range columns {
			if raw, ok := values[i].([]byte); ok {
				resultMap[key] = string(raw)
			} else {
				resultMap[key] = fmt.Sprint(values[i])
			}
		}
		results = append(results, resultMap)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取行失败: %w", err)
	}

	return results, nil
}

// E执行事务 在事务中执行非 nil 的回调。使用回调收到的 tx 操作数据库，回调返回 nil 时尝试提交，返回错误时回滚并传出错误。
//
// 内存数据库只使用一条连接。回调中请通过 tx 执行全部读写，直接调用原实例会等待当前事务释放连接。
func (e *ESqlite) E执行事务(f func(tx *gorm.DB) error) error {
	db, err := e.current()
	if err != nil {
		return err
	}
	if f == nil {
		return errors.New("事务回调不能为空")
	}
	return db.Transaction(f)
}
