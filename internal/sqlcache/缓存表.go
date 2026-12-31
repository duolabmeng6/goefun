package sqlcache

import (
	"database/sql"
	"strings"
)

// SQLite 的 table_info 按列序号、名称、声明类型、非空标志、默认值、主键序号返回结果。
const sqliteInfo = "PRAGMA table_info('ecache')"

// columns 只读取缓存表的列名及类型，返回前释放连接，避免单连接 SQLite 自锁。
func columns(db *sql.DB, query string, args ...any) (map[string]string, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := make(map[string]string)
	var name, kind string
	target := []any{&name, &kind}
	if query == sqliteInfo {
		var ignore any
		target = []any{&ignore, &name, &kind, &ignore, &ignore, &ignore}
	}
	for rows.Next() {
		if err := rows.Scan(target...); err != nil {
			return nil, err
		}
		cols[strings.ToLower(name)] = strings.ToLower(kind)
	}
	return cols, rows.Err()
}

// prepareSQLite 保留原表、索引和附加列。仅在新补键列时添加唯一约束，原有行的键可以为 NULL。
func prepareSQLite(db *sql.DB) error {
	cols, err := columns(db, sqliteInfo)
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		_, err = db.Exec("CREATE TABLE IF NOT EXISTS ecache (k text PRIMARY KEY,v text,end_time integer)")
		return err
	}
	var ddl []string
	if _, ok := cols["k"]; !ok {
		ddl = append(ddl, "ALTER TABLE ecache ADD COLUMN k text", "CREATE UNIQUE INDEX ecache_key ON ecache(k)")
	}
	if _, ok := cols["v"]; !ok {
		ddl = append(ddl, "ALTER TABLE ecache ADD COLUMN v text")
	}
	if _, ok := cols["end_time"]; !ok {
		ddl = append(ddl, "ALTER TABLE ecache ADD COLUMN end_time integer")
	}
	if len(ddl) == 0 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range ddl {
		if _, err = tx.Exec(q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// prepareMySQL 对齐原缓存表的键宽度、长文本和有符号秒数。只对缺列或较窄的旧列发出 ALTER。
func prepareMySQL(db *sql.DB) error {
	cols, err := columns(db, "SELECT column_name,data_type FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='ecache'")
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		_, err = db.Exec("CREATE TABLE IF NOT EXISTS ecache (k varchar(191) PRIMARY KEY,v longtext,end_time bigint)")
		return err
	}
	var changes []string
	if cols["k"] == "" {
		changes = append(changes, "ADD COLUMN k varchar(191) UNIQUE")
	}
	switch cols["v"] {
	case "":
		changes = append(changes, "ADD COLUMN v longtext")
	case "char", "varchar", "tinytext", "text", "mediumtext":
		changes = append(changes, "MODIFY COLUMN v longtext")
	}
	switch cols["end_time"] {
	case "":
		changes = append(changes, "ADD COLUMN end_time bigint")
	case "tinyint", "smallint", "mediumint", "int":
		changes = append(changes, "MODIFY COLUMN end_time bigint")
	}
	if len(changes) == 0 {
		return nil
	}
	_, err = db.Exec("ALTER TABLE ecache " + strings.Join(changes, ", "))
	return err
}
