package mysql

import (
	"encoding/json"
	"reflect"
	"testing"
)

// testDB 将内存库的生命周期绑定到当前测试。
func testDB(t *testing.T) *Mysql数据库操作类 {
	t.Helper()
	db := exampleDB()
	t.Cleanup(db.E关闭数据库)
	return db
}

type testItem struct {
	Name string
	Qty  int
}

// checkItems 从连接池读取全部商品，按名称顺序核对行数和每行内容。
func checkItems(t *testing.T, db *Mysql数据库操作类, want []testItem) {
	t.Helper()
	rows, err := db.db.Query("SELECT name, qty FROM items ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []testItem
	for rows.Next() {
		var item testItem
		if err := rows.Scan(&item.Name, &item.Qty); err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("记录数 %d，期望 %d，商品 %v", len(got), len(want), got)
	}
	for i, item := range want {
		if got[i] != item {
			t.Errorf("第 %d 行 %v，期望 %v", i+1, got[i], item)
		}
	}
}

// TestMysql数据库操作类_E关闭数据库 关闭连接池后不再接受请求，未连接的实例也可安全关闭。
func TestMysql数据库操作类_E关闭数据库(t *testing.T) {
	db := exampleDB()
	db.E关闭数据库()
	if db.db.Ping() == nil {
		t.Error("底层数据库未关闭")
	}
	NewMysql数据库操作类().E关闭数据库()
}

// TestMysql数据库操作类_Query 核对匹配的文本列和查询错误。
func TestMysql数据库操作类_Query(t *testing.T) {
	db := testDB(t)
	rows, err := db.Query("SELECT name FROM items WHERE qty = :qty", H{"qty": 2})
	if err != nil || len(rows) != 1 || rows[0]["name"] != "茶" {
		t.Fatalf("商品 %v，错误 %v", rows, err)
	}
	if _, err = db.Query("SELECT name FROM items WHERE qty = :qty", H{}); err == nil {
		t.Error("查询缺少参数或目标表时应报错")
	}
}

// TestMysql数据库操作类_E查询 核对匹配的文本列和查询错误。
func TestMysql数据库操作类_E查询(t *testing.T) {
	db := testDB(t)
	rows, err := db.E查询("SELECT name FROM items WHERE qty = :qty", H{"qty": 2})
	if err != nil || len(rows) != 1 || rows[0]["name"] != "茶" {
		t.Fatalf("商品 %v，错误 %v", rows, err)
	}
	if _, err = db.E查询("SELECT name FROM items WHERE qty = :qty", H{}); err == nil {
		t.Error("查询缺少参数或目标表时应报错")
	}
}

// TestMysql数据库操作类_QueryRaw 核对匹配的文本列和查询错误。
func TestMysql数据库操作类_QueryRaw(t *testing.T) {
	db := testDB(t)
	rows, err := db.QueryRaw("SELECT name FROM items WHERE qty = ?", []interface{}{2})
	if err != nil || len(rows) != 1 || rows[0]["name"] != "茶" {
		t.Fatalf("商品 %v，错误 %v", rows, err)
	}
	if _, err = db.QueryRaw("SELECT name FROM missing", nil); err == nil {
		t.Error("查询缺少参数或目标表时应报错")
	}
}

// TestMysql数据库操作类_命名写入 核对中英文写入方法的插入编号或影响行数、实际记录和语句错误。
func TestMysql数据库操作类_命名写入(t *testing.T) {
	type statement struct {
		query  string
		args   H
		result int64
		want   []testItem
	}
	insert := statement{
		"INSERT INTO items(name) VALUES (:name)", H{"name": "梨"},
		2, []testItem{{"梨", 1}, {"茶", 2}},
	}
	update := statement{
		"UPDATE items SET qty = :qty WHERE name = :name", H{"qty": 5, "name": "茶"},
		1, []testItem{{"茶", 5}},
	}
	remove := statement{"DELETE FROM items WHERE name = :name", H{"name": "茶"}, 1, nil}
	for _, tc := range []struct {
		name string
		exec func(*Mysql数据库操作类, string, map[string]any) (int64, error)
		statement
	}{
		{"Insert", (*Mysql数据库操作类).Insert, insert},
		{"E插入", (*Mysql数据库操作类).E插入, insert},
		{"Update", (*Mysql数据库操作类).Update, update},
		{"E更新", (*Mysql数据库操作类).E更新, update},
		{"Delete", (*Mysql数据库操作类).Delete, remove},
		{"E删除", (*Mysql数据库操作类).E删除, remove},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			got, err := tc.exec(db, tc.query, tc.args)
			if err != nil || got != tc.result {
				t.Fatalf("返回 %d，期望 %d，错误 %v", got, tc.result, err)
			}
			checkItems(t, db, tc.want)
			if _, err := tc.exec(db, "INVALID STATEMENT", nil); err == nil {
				t.Error("无效语句应报错")
			}
		})
	}
}

// TestMysql数据库操作类_ExecRaw 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_ExecRaw(t *testing.T) {
	db := testDB(t)
	v, err := db.ExecRaw("UPDATE items SET qty = ? WHERE name = ?", []interface{}{5, "茶"})
	if err != nil || v != 1 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count); err != nil || count != 1 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	var qty int
	if err := db.db.QueryRow("SELECT qty FROM items WHERE name = ?", "茶").Scan(&qty); err != nil || qty != 5 {
		t.Errorf("数量 %d，错误 %v", qty, err)
	}
	if _, err = db.ExecRaw("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_Count 验证计数和缺少 COUNT 表达式的错误。
func TestMysql数据库操作类_Count(t *testing.T) {
	db := testDB(t)
	v, err := db.Count("SELECT COUNT(*) FROM items WHERE qty > :n", H{"n": 1})
	if err != nil || v != 1 {
		t.Fatalf("计数 %d，错误 %v", v, err)
	}
	if _, err = db.Count("SELECT name FROM items", nil); err == nil {
		t.Error("普通查询不能用作计数语句")
	}
}

// TestMysql数据库操作类_CountRaw 验证计数和缺少 COUNT 表达式的错误。
func TestMysql数据库操作类_CountRaw(t *testing.T) {
	db := testDB(t)
	v, err := db.CountRaw("SELECT COUNT(*) FROM items WHERE qty > ?", []interface{}{1})
	if err != nil || v != 1 {
		t.Fatalf("计数 %d，错误 %v", v, err)
	}
	if _, err = db.CountRaw("SELECT name FROM items", nil); err == nil {
		t.Error("普通查询不能用作计数语句")
	}
}

// TestMysql数据库操作类_事务 交叉使用中英文事务入口，核对提交、回滚和重复结束的结果。
func TestMysql数据库操作类_事务(t *testing.T) {
	begins := []struct {
		name  string
		begin func(*Mysql数据库操作类) error
	}{
		{"BeginTransaction", (*Mysql数据库操作类).BeginTransaction},
		{"E开始事务", (*Mysql数据库操作类).E开始事务},
	}
	committed := []testItem{{"苹果", 1}, {"茶", 2}}
	rolledBack := []testItem{{"茶", 2}}
	ends := []struct {
		name string
		end  func(*Mysql数据库操作类) error
		want []testItem
	}{
		{"CommitTransaction", (*Mysql数据库操作类).CommitTransaction, committed},
		{"E提交事务", (*Mysql数据库操作类).E提交事务, committed},
		{"RollbackTransaction", (*Mysql数据库操作类).RollbackTransaction, rolledBack},
		{"E回滚事务", (*Mysql数据库操作类).E回滚事务, rolledBack},
	}
	for _, start := range begins {
		for _, finish := range ends {
			t.Run(start.name+"/"+finish.name, func(t *testing.T) {
				db := testDB(t)
				if err := start.begin(db); err != nil {
					t.Fatal(err)
				}
				if db.tx == nil {
					t.Fatal("未建立事务")
				}
				if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
					t.Fatal(err)
				}
				if err := finish.end(db); err != nil {
					t.Fatal(err)
				}
				if db.tx != nil {
					t.Fatal("事务结束后应清除句柄")
				}
				if err := finish.end(db); err == nil {
					t.Error("重复结束事务应报错")
				}
				checkItems(t, db, finish.want)
			})
		}
	}
}

// TestMysql数据库操作类_GetTableInfo 验证模拟列的名称、类型、注释及空结果。
func TestMysql数据库操作类_GetTableInfo(t *testing.T) {
	db := testDB(t)
	info, err := db.GetTableInfo("items")
	if err != nil {
		t.Fatal(err)
	}
	v, ok := info.Get("name")
	if !ok || v["dataType"] != "text" || v["comment"] != "商品名" {
		t.Errorf("列信息 %v", v)
	}
	none, err := db.GetTableInfo("other")
	if err != nil || none.Len() != 0 {
		t.Errorf("未知表返回 %v，错误 %v", none, err)
	}
}

// TestMysql数据库操作类_GetAllTableName 按库名过滤元数据，不返回其他库的表。
func TestMysql数据库操作类_GetAllTableName(t *testing.T) {
	db := testDB(t)
	if _, err := db.db.Exec("INSERT INTO information_schema.TABLES VALUES ('other','logs')"); err != nil {
		t.Fatal(err)
	}
	names, err := db.GetAllTableName()
	if err != nil || !reflect.DeepEqual(names, []string{"items"}) {
		t.Fatalf("表名 %v，错误 %v", names, err)
	}
}

// TestQueryAndReturnJSON 对照一行查询数据的 JSON 表示和无效语句错误。
func TestQueryAndReturnJSON(t *testing.T) {
	db := testDB(t)
	rows, err := db.Query("SELECT name,qty FROM items", nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(rows)
	if err != nil || string(data) != `[{"name":"茶","qty":2}]` {
		t.Errorf("编码 %s，错误 %v", data, err)
	}
	if _, err = db.Query("INVALID STATEMENT", nil); err == nil {
		t.Error("无效查询应报错")
	}
}

// TestMySQLQueryBuilder_Get 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_Get(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("name", "qty").Where("qty", ">", 1).Get()
	if err != nil || len(v) != 1 || v[0]["name"] != "茶" || v[0]["qty"] != 2 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	if _, err = q.From("absent").Get(); err == nil {
		t.Fatal("缺少表应报错")
	}
}

// TestMySQLQueryBuilder_First 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_First(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("name").OrderBy("qty", "DESC").First()
	if err != nil || v["name"] != "茶" {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	if _, err = q.Where("qty", ">", 9).First(); err == nil {
		t.Fatal("空结果应返回错误")
	}
}

// TestMySQLQueryBuilder_Count 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_Count(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("qty", ">", 0).Paginate(5, 3).Count()
	if err != nil || v != 1 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	if _, err = q.From("absent").Count(); err == nil {
		t.Fatal("缺少表应报错")
	}
}

// TestMySQLQueryBuilder_GetInt 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_GetInt(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Select("COUNT(*)").GetInt()
	if err != nil || v != 1 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	if _, err = q.Select("name").GetInt(); err == nil {
		t.Fatal("应显式指定计数表达式")
	}
}

// TestMySQLQueryBuilder_Delete 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_Delete(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("name", "=", "茶").Delete()
	if err != nil || v != 1 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	var count int
	if err := db.db.QueryRow("SELECT COUNT(*) FROM items").Scan(&count); err != nil || count != 0 {
		t.Fatalf("剩余 %d 行，错误 %v", count, err)
	}
}

// TestMySQLQueryBuilder_Insert 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_Insert(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Insert(H{"name": "梨"})
	if err != nil || v != 2 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	if _, err = q.Insert(H{"name": "梨"}); err == nil {
		t.Fatal("重复商品名应报错")
	}
}

// TestMySQLQueryBuilder_Update 对照构建器执行结果和数据库状态或错误。
func TestMySQLQueryBuilder_Update(t *testing.T) {
	db := testDB(t)
	q := NewMySQL查询构建器(db).From("items")
	v, err := q.Where("name", "=", "茶").Update(H{"qty": 4})
	if err != nil || v != 1 {
		t.Fatalf("执行结果 %v，错误 %v", v, err)
	}
	var qty int
	if err := db.db.QueryRow("SELECT qty FROM items").Scan(&qty); err != nil || qty != 4 {
		t.Fatalf("数量 %d，错误 %v", qty, err)
	}
	if _, err = q.Update(H{}); err == nil {
		t.Fatal("空更新应报错")
	}
}

// TestQueryRawColumnTypes 使用带显式列类型的内存表验证多行扫描和日期空值。
func TestQueryRawColumnTypes(t *testing.T) {
	db := testDB(t)
	_, err := db.db.Exec("CREATE TABLE samples (id INT,price DOUBLE,flag BIT,content BLOB,placed DATE,note VARCHAR)")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.db.Exec("INSERT INTO samples VALUES (1, 2.75, 1, x'01fe', '2025-02-01', '茶'),(2, 0, 0, x'05', NULL, '梨')")
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.QueryRaw("SELECT * FROM samples WHERE id >= ? ORDER BY id", []interface{}{1})
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]interface{}{
		{"id": 1, "price": 2.75, "flag": true, "content": []byte{1, 254}, "placed": "2025-02-01T00:00:00Z", "note": "茶"},
		{"id": 2, "price": float64(0), "flag": false, "content": []byte{5}, "placed": nil, "note": "梨"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("多行扫描结果 %#v，期望 %#v", got, want)
	}
	if _, err := db.QueryRaw("SELECT id FROM samples WHERE id = ?", nil); err == nil {
		t.Error("缺少位置参数应返回错误")
	}
	if _, err := db.db.Exec("UPDATE samples SET price = NULL WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.QueryRaw("SELECT price FROM samples WHERE id = 1", nil); err == nil {
		t.Error("扫描到不接受 NULL 的浮点数应返回错误")
	}
}
