package mysql

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MySQLQueryBuilder 累计可变的 SQL 查询条件。链式设置会修改实例，不应并发共用。
type MySQLQueryBuilder struct {
	db            *Mysql数据库操作类
	selectCols    []string
	fromTable     string
	whereConds    []string
	whereArgs     []interface{}
	orWhereConds  []string
	orWhereArgs   []interface{}
	orderCols     []string
	limit         []int64
	isDeleteQuery bool
}

// NewMySQLQueryBuilder 创建未绑定数据库的构建器，用于通过 [MySQLQueryBuilder.ToSQL] 预览语句和参数。
func NewMySQLQueryBuilder() *MySQLQueryBuilder {
	return &MySQLQueryBuilder{}
}

// NewMySQL查询构建器 创建使用指定数据库的查询构建器。执行读写前必须保证数据库已连接。
func NewMySQL查询构建器(db *Mysql数据库操作类) *MySQLQueryBuilder {
	return &MySQLQueryBuilder{
		db: db,
	}
}

// Select 替换返回列列表，未指定列时选择所有列。列名会直接拼入 SQL，仅使用受控表达式。
func (qb *MySQLQueryBuilder) Select(cols ...string) *MySQLQueryBuilder {
	qb.selectCols = cols
	return qb
}

// From 设置目标表并清空原有筛选、排序和分页条件，保留已选列。请先指定可信表名，再配置条件。
func (qb *MySQLQueryBuilder) From(table string) *MySQLQueryBuilder {
	qb.fromTable = table
	//执行后清空所有的条件
	qb.whereConds = nil
	qb.whereArgs = nil
	qb.orWhereConds = nil
	qb.orWhereArgs = nil
	qb.orderCols = nil
	qb.limit = nil

	return qb
}

// Where 添加用 AND 连接的筛选条件。列名与运算符直接拼入语句，只有值通过参数绑定。
func (qb *MySQLQueryBuilder) Where(column string, operator string, value interface{}) *MySQLQueryBuilder {
	qb.whereConds = append(qb.whereConds, fmt.Sprintf("%s %s ?", column, operator))
	qb.whereArgs = append(qb.whereArgs, value)
	return qb
}

// OrWhere 添加用 OR 连接的备选条件。生成语句时此组排在所有 Where 条件之后，按参数绑定值。
func (qb *MySQLQueryBuilder) OrWhere(column string, operator string, value interface{}) *MySQLQueryBuilder {
	qb.orWhereConds = append(qb.orWhereConds, fmt.Sprintf("%s %s ?", column, operator))
	qb.orWhereArgs = append(qb.orWhereArgs, value)
	return qb
}

// OrderBy 替换排序条件，按空格拼接各参数。多个排序列需要自行写入逗号，输入须为可信排序表达式。
func (qb *MySQLQueryBuilder) OrderBy(cols ...string) *MySQLQueryBuilder {
	qb.orderCols = cols
	return qb
}

// Limit 设置从 0 开始的偏移量和最多返回的行数。两个参数直接写入 SQL，须非负。
func (qb *MySQLQueryBuilder) Limit(offset, limit int64) *MySQLQueryBuilder {
	qb.limit = []int64{offset, limit}
	return qb
}

// Paginate 按每页条数 total 和从 1 开始的当前页设置分页。页码小于 1 时按第一页处理。
func (qb *MySQLQueryBuilder) Paginate(total int64, current_pages int64) *MySQLQueryBuilder {
	if current_pages <= 0 {
		current_pages = 1
	}
	current_pages = (current_pages - 1) * total

	qb.limit = []int64{current_pages, total}
	return qb
}

// Count 用当前表和筛选条件统计行数，不套用原查询的选列、排序和分页。需绑定数据库。
func (qb *MySQLQueryBuilder) Count() (int64, error) {
	//copy一个新的对象返回
	countQueryBuilder := NewMySQL查询构建器(qb.db)
	countQueryBuilder.selectCols = []string{"count(*) as count"}
	countQueryBuilder.fromTable = qb.fromTable
	countQueryBuilder.whereArgs = qb.whereArgs
	countQueryBuilder.whereConds = qb.whereConds
	countQueryBuilder.orWhereArgs = qb.orWhereArgs
	countQueryBuilder.orWhereConds = qb.orWhereConds
	return countQueryBuilder.GetInt()
}

// ToSQL 返回 SQL 和按占位符顺序排列的参数，不执行查询。先添加 AND 分组的参数，再添加 OR 分组的参数。
func (qb *MySQLQueryBuilder) ToSQL() (string, []interface{}) {
	var sb strings.Builder
	args := make([]interface{}, 0, len(qb.selectCols)+len(qb.whereArgs)+len(qb.orWhereArgs)+len(qb.orderCols)+2)

	if qb.isDeleteQuery {
		sb.WriteString("DELETE FROM ")
		sb.WriteString(qb.fromTable)
	} else {
		sb.WriteString("SELECT ")
		if len(qb.selectCols) == 0 {
			sb.WriteString("*")
		} else {
			sb.WriteString(strings.Join(qb.selectCols, ", "))
		}

		sb.WriteString(" FROM ")
		sb.WriteString(qb.fromTable)
	}

	if len(qb.whereConds) > 0 || len(qb.orWhereConds) > 0 {
		sb.WriteString(" WHERE ")

		// Join WHERE conditions
		if len(qb.whereConds) > 0 {
			sb.WriteString(strings.Join(qb.whereConds, " AND "))
			args = append(args, qb.whereArgs...)
		}

		// Join OR WHERE conditions
		if len(qb.orWhereConds) > 0 {
			if len(qb.whereConds) > 0 {
				sb.WriteString(" OR ")
			}
			sb.WriteString(strings.Join(qb.orWhereConds, " OR "))
			args = append(args, qb.orWhereArgs...)
		}
	}

	if !qb.isDeleteQuery && len(qb.orderCols) > 0 {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(strings.Join(qb.orderCols, " "))
	}

	if !qb.isDeleteQuery && len(qb.limit) > 0 {
		sb.WriteString(" LIMIT " + strconv.FormatInt(qb.limit[0], 10) + "," + strconv.FormatInt(qb.limit[1], 10))
	}

	query := sb.String()
	return query, args
}

// Get 执行构造的查询，返回全部匹配行或错误。会打印语句和参数，避免传入敏感数据。
func (qb *MySQLQueryBuilder) Get() ([]map[string]interface{}, error) {
	query, args := qb.ToSQL()
	fmt.Println("query", query)
	fmt.Println("args", args)
	rows, err := qb.db.QueryRaw(query, args)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// GetInt 执行当前计数语句并读取单列 int64。需显式选择含 COUNT( 的表达式，也可使用 [MySQLQueryBuilder.Count] 自动构造。
func (qb *MySQLQueryBuilder) GetInt() (int64, error) {
	query, args := qb.ToSQL()
	fmt.Println("query", query)
	fmt.Println("args", args)
	rows, err := qb.db.CountRaw(query, args)
	if err != nil {
		return 0, err
	}
	return rows, nil
}

// First 设置 LIMIT 0,1 后查询第一行，无匹配时返回错误。会覆盖已有分页设置，需指定排序以保证结果可重复。
func (qb *MySQLQueryBuilder) First() (map[string]interface{}, error) {
	//设置limit=1
	qb.limit = []int64{0, 1}
	query, args := qb.ToSQL()
	fmt.Println("query", query)
	fmt.Println("args", args)
	result, err := qb.db.QueryRaw(query, args)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, errors.New("not found")
	}
	return result[0], nil
}

// Delete 删除符合筛选条件的记录并返回影响行数。排序和分页对删除无效，缺少条件会删除整表。
func (qb *MySQLQueryBuilder) Delete() (int64, error) {
	qb.isDeleteQuery = true
	query, args := qb.ToSQL()
	qb.isDeleteQuery = false
	fmt.Println("query", query, "args", args)
	i, err := qb.db.ExecRaw(query, args)

	if err != nil {
		return 0, err
	}
	return i, nil
}

// Insert 用非空映射插入一行并返回最后插入的 ID。键作为列名直接拼接，值通过参数绑定。传入空映射会 panic。
func (qb *MySQLQueryBuilder) Insert(data map[string]interface{}) (int64, error) {
	columns := make([]string, 0)
	values := make([]interface{}, 0)

	for column, value := range data {
		columns = append(columns, column)
		values = append(values, value)
	}

	columnStr := strings.Join(columns, ", ")
	valueStr := strings.Repeat("?, ", len(columns))
	valueStr = valueStr[:len(valueStr)-2]

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", qb.fromTable, columnStr, valueStr)
	fmt.Println("INSERT", query)
	stmt, err := qb.db.db.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(values...)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// Update 按筛选条件更新映射中的字段，返回受影响行数。空映射返回错误，未设置条件时会更新整表。
//
// 映射键直接用作列名。请使用可信列名，注意 SQL 和参数会被输出。
func (qb *MySQLQueryBuilder) Update(data map[string]interface{}) (int64, error) {
	if len(data) == 0 {
		return 0, errors.New("no data provided for update")
	}

	setValues := make([]string, 0)
	setArgs := make([]interface{}, 0)

	for column, value := range data {
		setValues = append(setValues, fmt.Sprintf("%s = ?", column))
		setArgs = append(setArgs, value)
	}

	setStr := strings.Join(setValues, ", ")

	whereStr, whereArgs := qb.getWhereClause()

	args := append(setArgs, whereArgs...)

	query := fmt.Sprintf("UPDATE %s SET %s%s", qb.fromTable, setStr, whereStr)

	fmt.Println("UPDATE", query)
	fmt.Println("args", args)

	stmt, err := qb.db.db.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(args...)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// getWhereClause 为更新操作生成 WHERE 子句和对应参数。没有条件时返回空子句和空切片。
func (qb *MySQLQueryBuilder) getWhereClause() (string, []interface{}) {
	whereClause := ""
	args := make([]interface{}, 0)

	if len(qb.whereConds) > 0 || len(qb.orWhereConds) > 0 {
		whereClause += " WHERE "

		// Join WHERE conditions
		if len(qb.whereConds) > 0 {
			whereClause += strings.Join(qb.whereConds, " AND ")
			args = append(args, qb.whereArgs...)
		}

		// Join OR WHERE conditions
		if len(qb.orWhereConds) > 0 {
			if len(qb.whereConds) > 0 {
				whereClause += " OR "
			}
			whereClause += strings.Join(qb.orWhereConds, " OR ")
			args = append(args, qb.orWhereArgs...)
		}
	}

	return whereClause, args
}
