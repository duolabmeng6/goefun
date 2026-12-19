// Package esqlite 使用 GORM 操作文件或内存中的 SQLite 数据库。
package esqlite

import (
	"fmt"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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

// ESqlite 管理一组数据库连接。用 [NewESqlite] 创建后选择存储方式。
type ESqlite struct {
	ESqliteI
	db *gorm.DB
}

// NewESqlite 创建尚未打开数据库的实例。先调用 [ESqlite.E打开数据库] 或 [ESqlite.E打开内存数据库]，成功后再安排关闭。
func NewESqlite() *ESqlite {
	return &ESqlite{
		db: nil,
	}
}

// E打开数据库 打开指定路径的 SQLite 数据库。文件不存在时尝试创建，失败时返回错误。重新打开前请先关闭已有连接。
func (e *ESqlite) E打开数据库(数据库文件 string) error {
	var err error
	e.db, err = gorm.Open(sqlite.Open(数据库文件), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("无法打开数据库: %w", err)
	}
	return nil
}

// E打开内存数据库 以 :memory: 打开临时 SQLite 数据库，打开失败时返回错误。数据只对相应连接可见，关闭后丢失。
func (e *ESqlite) E打开内存数据库() error {
	var err error
	e.db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("无法打开内存数据库: %w", err)
	}
	return nil
}

// E关闭数据库 关闭成功打开的底层数据库连接池并返回关闭错误。尚未打开数据库时调用可能 panic。
func (e *ESqlite) E关闭数据库() error {
	var err error
	sqlDB, err := e.db.DB()
	err = sqlDB.Close()
	if err != nil {
		return fmt.Errorf("无法关闭数据库: %w", err)
	}
	return nil
}

// E执行SQL 执行一条建表或写入等无需读取结果集的语句，失败时返回错误。此接口直接使用 SQL 文本，不能拼接外部输入。
func (e *ESqlite) E执行SQL(命令 string) error {
	result := e.db.Exec(命令)
	if result.Error != nil {
		return fmt.Errorf("执行SQL失败: %w", result.Error)
	}
	return nil
}

// E执行查询SQL 执行查询，将每行按列名映射为文本。无匹配行时返回空切片。
//
// 字节切片按字符串转换，其他值按默认格式输出，SQL NULL 表示为字符串 <nil>。重复列名会覆盖之前的值。查询、扫描或读取出错时返回错误。
func (e *ESqlite) E执行查询SQL(命令 string) ([]map[string]interface{}, error) {
	rows, err := e.db.Raw(命令).Rows()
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

		resultMap := map[string]interface{}{}
		for k, v := range values {
			key := columns[k]
			value := ""
			switch v := v.(type) {
			case []byte:
				value = string(v)
			default:
				value = fmt.Sprintf("%v", v)
			}
			resultMap[key] = value
		}
		results = append(results, resultMap)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取行失败: %w", err)
	}

	return results, nil
}

// E执行事务 在事务中执行非 nil 的回调。使用回调收到的 tx 操作数据库，回调返回 nil 时尝试提交，返回错误时回滚并传出错误。
func (e *ESqlite) E执行事务(f func(tx *gorm.DB) error) error {
	return e.db.Transaction(func(tx *gorm.DB) error {
		return f(tx)
	})
}
