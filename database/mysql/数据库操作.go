// Package mysql 封装 MySQL 命名参数、位置参数、计数和查询构建。
//
// 应将外部输入作为参数值绑定，只使用受控的表名、列名和 SQL 片段。
// 部分方法输出语句及参数。事务适用范围见 [Mysql数据库操作类.BeginTransaction]。
package mysql

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/elliotchance/orderedmap/v2"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/duolabmeng6/goefun/v3/text"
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
	db     *sqlx.DB
	tx     *sqlx.Tx
	dbName string
}

// NewMysql数据库操作类 创建尚未连接的数据库操作对象。先调用 [Mysql数据库操作类.Connect]，连接成功后应安排关闭。
func NewMysql数据库操作类() *Mysql数据库操作类 {
	return &Mysql数据库操作类{}
}

// E关闭数据库 关闭已建立的数据库连接池。未连接时无操作，关闭失败时会 panic。
func (op *Mysql数据库操作类) E关闭数据库() {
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

// E开始事务 打开并保存一个事务。当前普通读写方法仍使用连接池，详见 [Mysql数据库操作类.BeginTransaction]。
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
	var err error
	op.db, err = sqlx.Connect("mysql", datasourceName)
	if err != nil {
		return err
	}

	//分析datasourceName的数据获取数据库的名称 gotest
	//获取第一个/的位置
	op.dbName = text.StrCut(datasourceName, "/$?")

	return nil
}

// LIMIT 根据从 1 开始的页码和每页条数生成带前导空格的 LIMIT 片段。请传入正整数，参数转换错误会被忽略。
func LIMIT(Page interface{}, PerPage interface{}) string {
	//转换为 int64
	page, _ := strconv.ParseInt(fmt.Sprintf("%v", Page), 10, 64)
	perPage, _ := strconv.ParseInt(fmt.Sprintf("%v", PerPage), 10, 64)

	return fmt.Sprintf(" LIMIT %d,%d", (page-1)*perPage, PerPage)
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

// QueryRaw 执行使用问号占位符的查询，按参数顺序绑定值，返回以列名为键的行切片。
//
// 常见数值和布尔列返回 Go 值。未识别的列类型会输出提示并尝试按字符串读取，部分 NULL 值可能导致扫描错误。
func (op *Mysql数据库操作类) QueryRaw(queryStr string, args []interface{}) ([]map[string]interface{}, error) {
	stmt, err := op.db.Prepare(queryStr)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	rows, err := stmt.Query(args...)
	if err != nil {
		return nil, err
	}

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0)
	values := make([]interface{}, len(columns))
	for i, columnType := range columnTypes {
		switch columnType.DatabaseTypeName() {
		case "INT", "BIGINT", "UNSIGNED INT", "UNSIGNED BIGINT":
			values[i] = new(int)
		case "FLOAT", "DOUBLE", "DECIMAL", "NUMERIC":
			values[i] = new(float64)
		case "DATE", "DATETIME", "TIMESTAMP":
			values[i] = new(sql.NullTime)
		case "TEXT", "VARCHAR":
			values[i] = new(string)
		case "BIT":
			values[i] = new(bool)
		case "BLOB":
			values[i] = &[]byte{}
		default:
			//打印未能处理的数据类型
			fmt.Println(errors.New("Query 未能正确处理的数据类型: " + columnType.DatabaseTypeName()))
			values[i] = new(string)
		}
	}
	for rows.Next() {
		err := rows.Scan(values...)
		if err != nil {
			return nil, err
		}

		result := make(map[string]interface{})
		for i, value := range values {
			switch v := value.(type) {
			case int, float64, bool, []byte:
				result[columns[i]] = v
			case string:
				result[columns[i]] = v
			case time.Time:
				if columnTypes[i].DatabaseTypeName() == "DATE" {
					result[columns[i]] = v.Format("2006-01-02")
				} else {
					result[columns[i]] = v.Format(time.RFC3339Nano)
				}
			case sql.NullTime:
				if v.Valid {
					result[columns[i]] = v.Time.Format(time.RFC3339Nano)
				} else {
					result[columns[i]] = nil
				}
			case *int:
				if v != nil {
					result[columns[i]] = *v
				} else {
					result[columns[i]] = nil
				}
			case *float64:
				if v != nil {
					result[columns[i]] = *v
				} else {
					result[columns[i]] = nil
				}
			case *bool:
				if v != nil {
					result[columns[i]] = *v
				} else {
					result[columns[i]] = nil
				}
			case *[]byte:
				if v != nil {
					result[columns[i]] = *v
				} else {
					result[columns[i]] = nil
				}
			case *string:
				if v != nil {
					result[columns[i]] = *v
				} else {
					result[columns[i]] = nil
				}
			case *time.Time:
				if v != nil {
					if columnTypes[i].DatabaseTypeName() == "DATE" {
						result[columns[i]] = v.Format("2006-01-02")
					} else {
						result[columns[i]] = v.Format(time.RFC3339Nano)
					}
				} else {
					result[columns[i]] = nil
				}
			case *sql.NullTime:
				if v != nil {
					if v.Valid {
						result[columns[i]] = v.Time.Format(time.RFC3339Nano)
					} else {
						result[columns[i]] = nil
					}
				} else {
					result[columns[i]] = nil
				}
			}
		}

		results = append(results, result)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return results, nil
}

// Query 执行带命名参数的查询，按列名返回每行数据。绑定参数或扫描失败时返回错误。
//
// 文本列返回字符串。部分数值、布尔和二进制列保留扫描指针，多行结果可能共享同一指针。需要这些列时可参阅 [Mysql数据库操作类.QueryRaw]。
func (op *Mysql数据库操作类) Query(queryStr string, args map[string]interface{}) ([]map[string]interface{}, error) {
	rows, err := op.db.NamedQuery(queryStr, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0)
	values := make([]interface{}, len(columns))
	for i, columnType := range columnTypes {
		switch columnType.DatabaseTypeName() {
		case "INT", "BIGINT", "UNSIGNED INT", "UNSIGNED BIGINT":
			values[i] = new(int)
		case "FLOAT", "DOUBLE", "DECIMAL", "NUMERIC":
			values[i] = new(float64)
		case "DATE", "DATETIME", "TIMESTAMP":
			values[i] = new(time.Time)
		case "TEXT", "VARCHAR":
			values[i] = new(string)
		case "BIT":
			values[i] = new(bool)
		case "BLOB":
			values[i] = &[]byte{}
		default:
			//打印未能处理的数据类型
			fmt.Println(errors.New("Query 未能正确处理的数据类型: " + columnType.DatabaseTypeName()))
			values[i] = new(string)
		}
	}

	for rows.Next() {
		err := rows.Scan(values...)
		if err != nil {
			return nil, err
		}

		result := make(map[string]interface{})
		for i, value := range values {
			switch v := value.(type) {
			case *int, *float64, *bool, *[]byte:
				result[columns[i]] = v
			case *string:
				result[columns[i]] = *v
			case *time.Time:
				if columnTypes[i].DatabaseTypeName() == "DATE" {
					result[columns[i]] = v.Format("2006-01-02")
				} else {
					result[columns[i]] = v.Format(time.RFC3339Nano)
				}
			}
		}
		results = append(results, result)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}
	//
	//jsonData, err := json.Marshal(results)
	//if err != nil {
	//	return nil, err
	//}

	return results, nil
}

// Insert 执行带命名参数的 INSERT，返回驱动报告的最后插入 ID。准备、执行或读取 ID 失败时返回错误。
func (op *Mysql数据库操作类) Insert(queryStr string, args map[string]interface{}) (int64, error) {
	stmt, err := op.db.PrepareNamed(queryStr)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(args)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// Update 执行带命名参数的更新，返回受影响的行数和错误。缺少限制条件可能更新整表。
func (op *Mysql数据库操作类) Update(queryStr string, args map[string]interface{}) (int64, error) {
	res, err := op.db.NamedExec(queryStr, args)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// Delete 执行带命名参数的删除，返回受影响的行数和错误。缺少限制条件可能删除整表。
func (op *Mysql数据库操作类) Delete(queryStr string, args map[string]interface{}) (int64, error) {
	res, err := op.db.NamedExec(queryStr, args)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// ExecRaw 依次绑定问号占位符的参数，执行语句并返回受影响的行数或错误。
func (op *Mysql数据库操作类) ExecRaw(queryStr string, args []interface{}) (int64, error) {
	stmt, err := op.db.Prepare(queryStr)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	res, err := stmt.Exec(args...)

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// Count 对带命名参数的计数语句读取单列 int64 结果。语句必须含 COUNT(，不区分大小写。无行时返回 0，多行时取最后一行。
func (op *Mysql数据库操作类) Count(queryStr string, args map[string]interface{}) (int64, error) {
	// 检查查询语句中是否有 COUNT 函数
	if !strings.Contains(strings.ToUpper(queryStr), "COUNT(") {
		return 0, errors.New("你的查询语句缺少 COUNT 函数")
	}
	rows, err := op.db.NamedQuery(queryStr, args)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := int64(0)
	for rows.Next() {
		err := rows.Scan(&count)
		if err != nil {
			return 0, err
		}
	}

	if rows.Err() != nil {
		return 0, rows.Err()
	}

	return count, nil
}

// CountRaw 对问号占位符的计数语句按顺序绑定参数，读取最后一行的单列计数。语句不含 COUNT( 时返回错误。
func (op *Mysql数据库操作类) CountRaw(queryStr string, args []interface{}) (int64, error) {
	// 检查查询语句中是否有 COUNT 函数
	if !strings.Contains(strings.ToUpper(queryStr), "COUNT(") {
		return 0, errors.New("你的查询语句缺少 COUNT 函数")
	}
	stmt, err := op.db.Prepare(queryStr)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	rows, err := stmt.Query(args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := int64(0)
	for rows.Next() {
		err := rows.Scan(&count)
		if err != nil {
			return 0, err
		}
	}

	if rows.Err() != nil {
		return 0, rows.Err()
	}

	return count, nil
}

// BeginTransaction 在已连接的数据库上创建一个事务并保存其句柄。请在下一次调用前提交或回滚。
//
// 普通查询、写入及构建器仍然使用连接池，不会自动加入该事务。请勿依赖此方法使这些调用具备原子性。
func (op *Mysql数据库操作类) BeginTransaction() error {
	tx, err := op.db.Beginx()
	if err != nil {
		return err
	}
	op.tx = tx
	return nil
}

// CommitTransaction 提交所保存的事务并清除句柄。没有事务或提交失败时返回错误。
func (op *Mysql数据库操作类) CommitTransaction() error {
	if op.tx == nil {
		return errors.New("Transaction not found")
	}
	err := op.tx.Commit()
	op.tx = nil
	if err != nil {
		return err
	}
	return nil
}

// RollbackTransaction 回滚所保存的事务并清除句柄。没有事务或回滚失败时返回错误。
func (op *Mysql数据库操作类) RollbackTransaction() error {
	if op.tx == nil {
		return errors.New("Transaction not found")
	}
	err := op.tx.Rollback()
	op.tx = nil
	if err != nil {
		return err
	}
	return nil
}

// GetTableInfo 查询当前库指定表的列名、数据类型与注释，按数据库返回顺序写入有序映射。
//
// 表名直接拼入查询并输出，仅接受受信任的表名。查询或读取失败返回错误。
func (op *Mysql数据库操作类) GetTableInfo(table string) (*orderedmap.OrderedMap[string, map[string]interface{}], error) {
	//获取mysql数据库的表结构和备注
	query := fmt.Sprintf("SELECT COLUMN_NAME, DATA_TYPE, COLUMN_COMMENT FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = '%s' AND TABLE_NAME = '%s'", op.dbName, table)
	println(query)
	rows, err := op.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := orderedmap.NewOrderedMap[string, map[string]interface{}]()
	for rows.Next() {
		var column, dataType, comment string
		err := rows.Scan(&column, &dataType, &comment)
		if err != nil {
			return nil, err
		}
		columns.Set(column, map[string]interface{}{
			"dataType": dataType,
			"comment":  comment,
		})
	}
	return columns, nil
}

// GetAllTableName 查询当前数据库的表名列表。顺序由数据库决定，查询或扫描失败时返回错误。
func (op *Mysql数据库操作类) GetAllTableName() ([]string, error) {
	// 获取mysql数据库中的所有表名称 返回 tableName
	query := fmt.Sprintf("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = '%s'", op.dbName)
	println(query)
	rows, err := op.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := make([]string, 0)
	for rows.Next() {
		var TABLE_NAME string
		err := rows.Scan(&TABLE_NAME)
		if err != nil {
			return nil, err
		}
		tables = append(tables, TABLE_NAME)
	}
	return tables, nil
}

// queryAndReturnJSON 执行可信的查询语句并将各行按列名编码为 JSON 数组。扫描或编码错误直接返回。
func queryAndReturnJSON(db *sql.DB, query string) ([]byte, error) {
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0)
	values := make([]interface{}, len(columns))
	for i, columnType := range columnTypes {
		switch columnType.DatabaseTypeName() {
		case "INT", "BIGINT":
			values[i] = new(int)
		case "FLOAT", "DOUBLE", "DECIMAL", "NUMERIC":
			values[i] = new(float64)
		case "DATE", "DATETIME":
			values[i] = new(time.Time)
		case "TEXT", "VARCHAR":
			values[i] = new(string)
		case "BIT":
			values[i] = new(bool)
		case "BLOB":
			values[i] = &[]byte{}
		default:
			values[i] = new(string)
		}
	}

	for rows.Next() {
		err := rows.Scan(values...)
		if err != nil {
			return nil, err
		}

		result := make(map[string]interface{})
		for i, value := range values {
			switch v := value.(type) {
			case *int, *float64, *bool, *[]byte:
				result[columns[i]] = v
			case *string:
				result[columns[i]] = *v
			case *time.Time:
				if columnTypes[i].DatabaseTypeName() == "DATE" {
					result[columns[i]] = v.Format("2006-01-02")
				} else {
					result[columns[i]] = v.Format(time.RFC3339Nano)
				}
			}
		}
		results = append(results, result)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	jsonData, err := json.Marshal(results)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}
