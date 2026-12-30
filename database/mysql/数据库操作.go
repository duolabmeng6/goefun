// Package mysql 封装 MySQL 命名参数、位置参数、计数和查询构建。
//
// 应将外部输入作为参数值绑定，只使用受控的表名、列名和 SQL 片段。
// 事务适用范围见 [Mysql数据库操作类.BeginTransaction]。
package mysql

import (
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/elliotchance/orderedmap/v2"
	driver "github.com/go-sql-driver/mysql"
)

// DatabaseOperator 描述数据库读写、计数及事务操作。其查询签名与当前 MySQL 封装不同。
type DatabaseOperator interface {

	// Connect 打开数据库并返回连接错误。
	Connect(string) error

	// Query 执行查询并返回按列名组织的行。
	Query(string) ([]map[string]interface{}, error)

	// Insert 按参数写入记录并返回新 ID。
	Insert(string, map[string]interface{}) (int64, error)

	// Update 更新匹配记录并返回影响行数。
	Update(string, map[string]interface{}) (int64, error)

	// Delete 删除匹配记录并返回影响行数。
	Delete(string, map[string]interface{}) (int64, error)

	// Count 执行计数语句并返回结果。
	Count(string, map[string]interface{}) (int64, error)

	// BeginTransaction 创建事务或返回错误。
	BeginTransaction() error

	// CommitTransaction 提交已开启的事务。
	CommitTransaction() error

	// RollbackTransaction 回滚已开启的事务。
	RollbackTransaction() error

	// QueryWithPagination 按分页参数查询并返回记录。
	QueryWithPagination(string, int, int) ([]map[string]interface{}, error)
}

// H 用字段名组织查询参数或写入值。
type H map[string]any

// Mysql数据库操作类 持有连接池和一个可选的事务句柄，事务状态不宜并发修改。
type Mysql数据库操作类 struct {
	db     *sql.DB
	tx     *sql.Tx
	dbName string
}

// NewMysql数据库操作类 创建尚未连接的数据库操作对象。先调用 [Mysql数据库操作类.Connect]，连接成功后应安排关闭。
func NewMysql数据库操作类() *Mysql数据库操作类 {
	return &Mysql数据库操作类{}
}

// E关闭数据库 回滚未结束的事务并关闭已建立的数据库连接池。未连接时无操作，关闭失败时会 panic。
func (op *Mysql数据库操作类) E关闭数据库() {
	if op.tx != nil {
		_ = op.RollbackTransaction()
	}
	if op.db != nil {
		err := op.db.Close()
		if err != nil {
			panic("关闭数据库连接失败：" + err.Error())
		}
	}
}

// E连接数据库 根据 MySQL 数据源名称连接数据库并验证连通性。连接失败返回错误，参见 [Mysql数据库操作类.Connect]。
func (op *Mysql数据库操作类) E连接数据库(数据库连接信息 string) error {
	return op.Connect(数据库连接信息)
}

// E查询 执行带命名参数的查询，逐行返回以列名为键的映射。值的类型和注意事项见 [Mysql数据库操作类.Query]。
func (op *Mysql数据库操作类) E查询(查询语句 string, 参数 map[string]interface{}) ([]map[string]interface{}, error) {
	return op.Query(查询语句, 参数)
}

// E插入 执行带命名参数的插入语句，返回最后插入的 ID 或错误。
func (op *Mysql数据库操作类) E插入(插入语句 string, 参数 map[string]interface{}) (int64, error) {
	return op.Insert(插入语句, 参数)
}

// E更新 执行带命名参数的更新语句，返回受影响行数或错误。调用方须提供合适的筛选条件。
func (op *Mysql数据库操作类) E更新(更新语句 string, 参数 map[string]interface{}) (int64, error) {
	return op.Update(更新语句, 参数)
}

// E删除 执行带命名参数的删除语句，返回受影响行数或错误。请在执行前核对删除条件。
func (op *Mysql数据库操作类) E删除(删除语句 string, 参数 map[string]interface{}) (int64, error) {
	return op.Delete(删除语句, 参数)
}

// E开始事务 开始同一实例的读写事务。事务期间请独占该实例，详见 [Mysql数据库操作类.BeginTransaction]。
func (op *Mysql数据库操作类) E开始事务() error {
	return op.BeginTransaction()
}

// E提交事务 提交当前保存的事务并清除句柄，没有活动事务时返回错误。
func (op *Mysql数据库操作类) E提交事务() error {
	return op.CommitTransaction()
}

// E回滚事务 回滚当前保存的事务并清除句柄，没有活动事务时返回错误。
func (op *Mysql数据库操作类) E回滚事务() error {
	return op.RollbackTransaction()
}

// Connect 使用 MySQL 驱动打开数据库并验证连接，失败时返回错误。成功后记录库名供元数据查询使用。
//
// 数据源名称可能包含凭据，请从受控配置获取。读取日期时间字段时需要驱动能返回相应的时间类型。
func (op *Mysql数据库操作类) Connect(datasourceName string) error {
	if op.tx != nil {
		return errors.New("事务期间不能重新连接")
	}
	db, err := sql.Open("mysql", datasourceName)
	if err != nil {
		return err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return err
	}

	// 新连接可用后再关闭旧连接。
	if op.db != nil {
		_ = op.db.Close()
	}
	op.db = db
	cfg, err := driver.ParseDSN(datasourceName)
	if err == nil {
		op.dbName = cfg.DBName
	}

	return nil
}

// LIMIT 根据从 1 开始的页码和每页条数生成带前导空格的 LIMIT 片段。请传入正整数，参数转换错误会被忽略。
func LIMIT(Page interface{}, PerPage interface{}) string {
	//转换为 int64
	page, _ := strconv.ParseInt(fmt.Sprintf("%v", Page), 10, 64)
	perPage, _ := strconv.ParseInt(fmt.Sprintf("%v", PerPage), 10, 64)

	return fmt.Sprintf(" LIMIT %d,%d", (page-1)*perPage, perPage)
}

// OrderBY 以列名和方向交替排列的参数生成带前导空格的 ORDER BY 片段。仅使用经允许的列名与排序方向。
func OrderBY(参数 ...interface{}) string {
	var orderStr string
	for i := 0; i < len(参数); i++ {
		if i%2 == 0 {
			orderStr += fmt.Sprintf(" %v", 参数[i])
		} else {
			orderStr += fmt.Sprintf(" %v,", 参数[i])
		}
	}
	return " ORDER BY" + strings.TrimRight(orderStr, ",")

}

// executor 约定连接池和事务共有的查询、写入操作。
type executor interface {
	// Query 执行查询，调用方负责关闭结果集。
	Query(query string, args ...any) (*sql.Rows, error)
	// Exec 执行不返回结果集的语句。
	Exec(query string, args ...any) (sql.Result, error)
}

// bind 为命名参数和位置参数选择同一个执行目标。活动事务存在期间不能转回连接池。
func (op *Mysql数据库操作类) bind(query string, args any) (executor, string, []any, error) {
	if op == nil || op.db == nil {
		return nil, "", nil, errors.New("数据库未连接")
	}
	var db executor = op.db
	if op.tx != nil {
		db = op.tx
	}
	if named, ok := args.(map[string]any); ok {
		sqlText, values, err := bindNamed(query, named)
		return db, sqlText, values, err
	}
	values, ok := args.([]any)
	if !ok {
		return nil, "", nil, errors.New("期望命名参数映射或位置参数切片")
	}
	return db, query, values, nil
}

// bindNamed 把命名参数换为问号，按出现顺序传值。记录第一个缺失的名称，读完整条语句后才报告，以免掩盖后续语法错误。
func bindNamed(query string, args map[string]any) (string, []any, error) {
	count := strings.Count(query, ":")
	if count == 0 {
		return query, []any{}, nil
	}
	var stmt strings.Builder
	stmt.Grow(len(query))
	// 双冒号和 := 不占参数，限制预留空间以免大量字面冒号造成浪费。
	values := make([]any, 0, min(count, 256))
	var missing string
	var failed bool
	for rest := query; rest != ""; {
		prefix, tail, _ := strings.Cut(rest, ":")
		stmt.WriteString(prefix)
		if tail == "" {
			break
		}
		switch tail[0] {
		case ':':
			stmt.WriteByte(':')
			rest = tail[1:]
		case '=':
			stmt.WriteString(":=")
			rest = tail[1:]
		default:
			n := 0
			for n < len(tail) && nameByte(tail[n], n == len(tail)-1) {
				n++
			}
			if n < len(tail) && tail[n] == ':' {
				return "", []any{}, fmt.Errorf("unexpected `:` while reading named param at %d", len(query)-len(tail)+n)
			}
			if !failed {
				if value, ok := args[tail[:n]]; ok {
					values = append(values, value)
				} else {
					missing, failed = tail[:n], true
				}
			}
			stmt.WriteByte('?')
			rest = tail[n:]
		}
	}
	if failed {
		return stmt.String(), values, fmt.Errorf("could not find name %s in %#v", missing, args)
	}
	return stmt.String(), values, nil
}

// nameByte 保留旧版按字节判断参数名的规则，整条语句末尾的点和下划线不计入名称。
func nameByte(c byte, last bool) bool {
	if c == '_' || c == '.' {
		return !last
	}
	return unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c))
}

// rows 绑定参数并发起查询。调用者负责关闭结果集。
func (op *Mysql数据库操作类) rows(query string, args any) (*sql.Rows, error) {
	db, statement, values, err := op.bind(query, args)
	if err != nil {
		return nil, err
	}
	return db.Query(statement, values...)
}

// QueryRaw 执行使用问号占位符的查询，按参数顺序绑定值，返回以列名为键的行切片。
//
// 数值、布尔和二进制列返回 Go 值。日期时间按 RFC3339Nano 输出，空日期为 nil。
// 未识别的列按字符串读取。不能赋给相应类型的 NULL 会返回扫描错误。
func (op *Mysql数据库操作类) QueryRaw(queryStr string, args []interface{}) ([]map[string]interface{}, error) {
	rows, err := op.rows(queryStr, args)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, false)
}

// Query 执行带命名参数的查询。占位符写成 :name，重复的名称复用同一个值，双冒号表示字面冒号。
// 缺少参数时错误可能包含整个参数映射，避免直接记录含敏感值的错误。
// 文本列返回字符串，数值、布尔和二进制列按原约定返回独立指针。
// DATE 输出年月日，其他日期时间按 RFC3339Nano 输出。需要直接取得数值时可使用 [Mysql数据库操作类.QueryRaw]。
func (op *Mysql数据库操作类) Query(queryStr string, args map[string]interface{}) ([]map[string]interface{}, error) {
	rows, err := op.rows(queryStr, args)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, true)
}

// bitValue 接收 MySQL 返回的二进制 BIT(1) 和通用数据库驱动的布尔表示。
type bitValue bool

// Scan 将单个二进制位转换为布尔值，其他输入遵循 database/sql/driver 的布尔转换规则。
func (v *bitValue) Scan(src any) error {
	if data, ok := src.([]byte); ok && len(data) == 1 && data[0] <= 1 {
		*v = data[0] == 1
		return nil
	}
	value, err := sqldriver.Bool.ConvertValue(src)
	if err != nil {
		return err
	}
	*v = bitValue(value.(bool))
	return nil
}

// scanRows 按列类型选择扫描目标，分别保留命名和位置参数查询的返回类型。
// 命名查询向调用方交付的指针不能在读取下一行时复用。
func scanRows(rows *sql.Rows, named bool) ([]map[string]any, error) {
	defer rows.Close()
	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0)
	cells := make([]any, len(columns))
	for rows.Next() {
		for i, c := range columns {
			if !named && cells[i] != nil {
				continue
			}
			switch c.DatabaseTypeName() {
			case "INT", "BIGINT", "UNSIGNED INT", "UNSIGNED BIGINT":
				cells[i] = new(int)
			case "FLOAT", "DOUBLE", "DECIMAL", "NUMERIC":
				cells[i] = new(float64)
			case "DATE", "DATETIME", "TIMESTAMP":
				if named {
					cells[i] = new(time.Time)
				} else {
					cells[i] = new(sql.NullTime)
				}
			case "BIT":
				cells[i] = new(bitValue)
			case "BLOB":
				cells[i] = new([]byte)
			default:
				cells[i] = new(string)
			}
		}
		if err = rows.Scan(cells...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columns))
		for i, dest := range cells {
			col := columns[i]
			var value any
			switch v := dest.(type) {
			case *string:
				value = *v
			case *time.Time:
				if col.DatabaseTypeName() == "DATE" {
					value = v.Format("2006-01-02")
				} else {
					value = v.Format(time.RFC3339Nano)
				}
			case *bitValue:
				if named {
					value = (*bool)(v)
				} else {
					value = bool(*v)
				}
			case *sql.NullTime:
				if v.Valid {
					value = v.Time.Format(time.RFC3339Nano)
				}
			default:
				if named {
					value = dest
				} else {
					value = reflect.ValueOf(dest).Elem().Interface()
				}
			}
			row[col.Name()] = value
		}
		result = append(result, row)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// execute 先检查执行错误，再向驱动请求插入编号或受影响行数。
func (op *Mysql数据库操作类) execute(query string, args any, insert bool) (int64, error) {
	db, statement, values, err := op.bind(query, args)
	if err != nil {
		return 0, err
	}
	res, err := db.Exec(statement, values...)
	if err != nil {
		return 0, err
	}
	if insert {
		return res.LastInsertId()
	}
	return res.RowsAffected()
}

// Insert 执行带命名参数的 INSERT，返回驱动报告的最后插入 ID。绑定、执行或读取 ID 失败时返回错误。
func (op *Mysql数据库操作类) Insert(queryStr string, args map[string]interface{}) (int64, error) {
	return op.execute(queryStr, args, true)
}

// Update 执行带命名参数的更新，返回受影响的行数和错误。缺少限制条件可能更新整表。
func (op *Mysql数据库操作类) Update(queryStr string, args map[string]interface{}) (int64, error) {
	return op.execute(queryStr, args, false)
}

// Delete 执行带命名参数的删除，返回受影响的行数和错误。缺少限制条件可能删除整表。
func (op *Mysql数据库操作类) Delete(queryStr string, args map[string]interface{}) (int64, error) {
	return op.execute(queryStr, args, false)
}

// ExecRaw 依次绑定问号占位符的参数，执行语句并返回受影响的行数或错误。
func (op *Mysql数据库操作类) ExecRaw(queryStr string, args []interface{}) (int64, error) {
	return op.execute(queryStr, args, false)
}

// Count 对带命名参数的计数语句读取单列 int64 结果。语句必须含 COUNT(，不区分大小写。无行时返回 0，多行时取最后一行。
func (op *Mysql数据库操作类) Count(queryStr string, args map[string]interface{}) (int64, error) {
	return op.countRows(queryStr, args)
}

// CountRaw 对问号占位符的计数语句按顺序绑定参数，读取最后一行的单列计数。语句不含 COUNT( 时返回错误。
func (op *Mysql数据库操作类) CountRaw(queryStr string, args []interface{}) (int64, error) {
	return op.countRows(queryStr, args)
}

// countRows 复用两种占位符的计数语义，不返回中途读取失败的部分结果。
func (op *Mysql数据库操作类) countRows(query string, args any) (int64, error) {
	if !strings.Contains(strings.ToUpper(query), "COUNT(") {
		return 0, errors.New("你的查询语句缺少 COUNT 函数")
	}
	rows, err := op.rows(query, args)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var count int64
	for rows.Next() {
		if err = rows.Scan(&count); err != nil {
			return 0, err
		}
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	return count, nil
}

// BeginTransaction 在已连接的数据库上创建事务。已有事务时返回错误并保留原事务。
//
// 同一实例的查询、写入、计数和查询构建器均使用该事务，直到提交或回滚。
// 事务期间请独占此实例，避免把其他请求的写入包含在内。
func (op *Mysql数据库操作类) BeginTransaction() error {
	if op.db == nil {
		return errors.New("数据库未连接")
	}
	if op.tx != nil {
		return errors.New("已有活动事务")
	}
	tx, err := op.db.Begin()
	if err == nil {
		op.tx = tx
	}
	return err
}

// CommitTransaction 提交所保存的事务并清除句柄。没有事务或提交失败时返回错误。
func (op *Mysql数据库操作类) CommitTransaction() error {
	if op.tx == nil {
		return errors.New("Transaction not found")
	}
	tx := op.tx
	op.tx = nil
	return tx.Commit()
}

// RollbackTransaction 回滚所保存的事务并清除句柄。没有事务或回滚失败时返回错误。
func (op *Mysql数据库操作类) RollbackTransaction() error {
	if op.tx == nil {
		return errors.New("Transaction not found")
	}
	tx := op.tx
	op.tx = nil
	return tx.Rollback()
}

// GetTableInfo 以参数绑定当前库名和表名，按数据库返回顺序读取列名、数据类型与注释。
func (op *Mysql数据库操作类) GetTableInfo(table string) (*orderedmap.OrderedMap[string, map[string]interface{}], error) {
	rows, err := op.rows("SELECT COLUMN_NAME, DATA_TYPE, COLUMN_COMMENT FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?", []any{op.dbName, table})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns := orderedmap.NewOrderedMap[string, map[string]any]()
	for rows.Next() {
		var column, dataType, comment string
		if err = rows.Scan(&column, &dataType, &comment); err != nil {
			return nil, err
		}
		columns.Set(column, map[string]any{"dataType": dataType, "comment": comment})
	}
	return columns, rows.Err()
}

// GetAllTableName 查询当前数据库的表名列表。顺序由数据库决定。
func (op *Mysql数据库操作类) GetAllTableName() ([]string, error) {
	rows, err := op.rows("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ?", []any{op.dbName})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := make([]string, 0)
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}
