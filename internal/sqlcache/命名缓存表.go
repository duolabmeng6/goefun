package sqlcache

import (
	"database/sql"
	"errors"
	"unicode"
)

// tableName 校验单个表名，禁止跨模式引用和数据库截断后产生的重名。
func tableName(name string) (string, error) {
	if name == "" {
		return "ecache", nil
	}
	if len(name) > 63 {
		return "", errors.New("缓存表名不能超过 63 字节")
	}
	for i, r := range name {
		if r != '_' && !unicode.IsLetter(r) && !(i > 0 && unicode.IsDigit(r)) {
			return "", errors.New("缓存表名只能包含字母、数字和下划线，首字符不能是数字")
		}
	}
	return name, nil
}

// UsePostgres 使用调用方提供的连接池，按需创建 PostgreSQL 缓存表。不接管连接池的关闭。
func UsePostgres(db *sql.DB, name string) (*Store, error) {
	if db == nil {
		return nil, errors.New("数据库连接池不能为空")
	}
	name, err := tableName(name)
	if err != nil {
		return nil, err
	}
	table := `"` + name + `"`
	// 已有表只检查所需的列，允许应用用户不持有建表权限。
	check := "SELECT k,v,end_time FROM " + table + " LIMIT 0"
	rows, err := db.Query(check)
	if err != nil {
		// PostgreSQL 驱动可提供 SQLSTATE。只有 42P01 表示缺表，权限等其他错误应原样返回。
		var state interface{ SQLState() string }
		if errors.As(err, &state) && state.SQLState() != "42P01" {
			return nil, err
		}
		if _, err = db.Exec("CREATE TABLE IF NOT EXISTS " + table + " (k text PRIMARY KEY,v text NOT NULL,end_time bigint NOT NULL)"); err != nil {
			return nil, err
		}
		rows, err = db.Query(check)
		if err != nil {
			return nil, err
		}
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	return newStore(db, "postgres", table), nil
}
