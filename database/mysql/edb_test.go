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

// TestMysql数据库操作类_Insert 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_Insert(t *testing.T) {
	db := testDB(t)
	v, err := db.Insert("INSERT INTO items(name) VALUES (:name)", H{"name": "梨"})
	if err != nil || v != 2 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 2 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	if _, err = db.Insert("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_E插入 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_E插入(t *testing.T) {
	db := testDB(t)
	v, err := db.E插入("INSERT INTO items(name) VALUES (:name)", H{"name": "梨"})
	if err != nil || v != 2 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 2 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	if _, err = db.E插入("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_Update 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_Update(t *testing.T) {
	db := testDB(t)
	v, err := db.Update("UPDATE items SET qty = :qty WHERE name = :name", H{"qty": 5, "name": "茶"})
	if err != nil || v != 1 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 1 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	var qty int
	if err := db.db.Get(&qty, "SELECT qty FROM items WHERE name = ?", "茶"); err != nil || qty != 5 {
		t.Errorf("数量 %d，错误 %v", qty, err)
	}
	if _, err = db.Update("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_E更新 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_E更新(t *testing.T) {
	db := testDB(t)
	v, err := db.E更新("UPDATE items SET qty = :qty WHERE name = :name", H{"qty": 5, "name": "茶"})
	if err != nil || v != 1 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 1 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	var qty int
	if err := db.db.Get(&qty, "SELECT qty FROM items WHERE name = ?", "茶"); err != nil || qty != 5 {
		t.Errorf("数量 %d，错误 %v", qty, err)
	}
	if _, err = db.E更新("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_Delete 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_Delete(t *testing.T) {
	db := testDB(t)
	v, err := db.Delete("DELETE FROM items WHERE name = :name", H{"name": "茶"})
	if err != nil || v != 1 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 0 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	if _, err = db.Delete("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
	}
}

// TestMysql数据库操作类_E删除 核对返回值、实际写入结果和语句错误。
func TestMysql数据库操作类_E删除(t *testing.T) {
	db := testDB(t)
	v, err := db.E删除("DELETE FROM items WHERE name = :name", H{"name": "茶"})
	if err != nil || v != 1 {
		t.Fatalf("返回 %d，错误 %v", v, err)
	}
	var count int
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 0 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	if _, err = db.E删除("INVALID STATEMENT", nil); err == nil {
		t.Error("无效语句应报错")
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
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 1 {
		t.Fatalf("记录数 %d，错误 %v", count, err)
	}
	var qty int
	if err := db.db.Get(&qty, "SELECT qty FROM items WHERE name = ?", "茶"); err != nil || qty != 5 {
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

// TestMysql数据库操作类_E开始事务 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_E开始事务(t *testing.T) {
	db := testDB(t)
	if err := db.E开始事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.E回滚事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.E回滚事务() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 1 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
	}
}

// TestMysql数据库操作类_E提交事务 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_E提交事务(t *testing.T) {
	db := testDB(t)
	if err := db.E开始事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.E提交事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.E提交事务() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 2 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
	}
}

// TestMysql数据库操作类_E回滚事务 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_E回滚事务(t *testing.T) {
	db := testDB(t)
	if err := db.E开始事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.E回滚事务(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.E回滚事务() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 1 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
	}
}

// TestMysql数据库操作类_BeginTransaction 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_BeginTransaction(t *testing.T) {
	db := testDB(t)
	if err := db.BeginTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.RollbackTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.RollbackTransaction() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 1 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
	}
}

// TestMysql数据库操作类_CommitTransaction 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_CommitTransaction(t *testing.T) {
	db := testDB(t)
	if err := db.BeginTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.CommitTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.CommitTransaction() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 2 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
	}
}

// TestMysql数据库操作类_RollbackTransaction 用包内事务句柄执行写入，并检查结束后的记录数及重复调用错误。
func TestMysql数据库操作类_RollbackTransaction(t *testing.T) {
	db := testDB(t)
	if err := db.BeginTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx == nil {
		t.Fatal("未建立事务")
	}
	if _, err := db.tx.Exec("INSERT INTO items(name) VALUES (?)", "苹果"); err != nil {
		db.tx.Rollback()
		t.Fatal(err)
	}
	if err := db.RollbackTransaction(); err != nil {
		t.Fatal(err)
	}
	if db.tx != nil || db.RollbackTransaction() == nil {
		t.Error("事务结束后应清除句柄")
	}
	var total int
	if err := db.db.Get(&total, "SELECT COUNT(*) FROM items"); err != nil || total != 1 {
		t.Fatalf("提交或回滚后有 %d 行，错误 %v", total, err)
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
	if err := db.db.Get(&count, "SELECT COUNT(*) FROM items"); err != nil || count != 0 {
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
	if err := db.db.Get(&qty, "SELECT qty FROM items"); err != nil || qty != 4 {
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
