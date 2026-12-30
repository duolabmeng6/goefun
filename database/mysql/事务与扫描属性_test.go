package mysql

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test扫描独立属性 同一类型的每行数据必须独立，命名与位置参数查询在解引用后等价。
func Test扫描独立属性(t *testing.T) {
	db := testDB(t)
	if _, err := db.db.Exec("CREATE TABLE cells (n INT, x DOUBLE, ok BIT, b BLOB, name TEXT)"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if _, err := db.db.Exec("INSERT INTO cells VALUES(?,?,?,?,?)", i, float64(i)/4, i%2, []byte{byte(i), 1}, fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := db.QueryRaw("SELECT * FROM cells WHERE n>=? ORDER BY n", []any{0})
	testcheck.NoError(t, err)
	named, err := db.E查询("SELECT * FROM cells WHERE n>=:min ORDER BY n", H{"min": 0})
	if err != nil || len(named) != 64 || len(raw) != 64 {
		t.Fatalf("行数 %d/%d，错误 %v", len(named), len(raw), err)
	}
	for i, row := range named {
		want := H{"n": i, "x": float64(i) / 4, "ok": i%2 == 1, "b": []byte{byte(i), 1}, "name": fmt.Sprint(i)}
		for key, expected := range want {
			v := reflect.ValueOf(row[key])
			if key != "name" {
				if v.Kind() != reflect.Pointer || v.IsNil() {
					t.Fatalf("行 %d 列 %s 类型 %T", i, key, row[key])
				}
				v = v.Elem()
			}
			if !reflect.DeepEqual(v.Interface(), expected) || !reflect.DeepEqual(raw[i][key], expected) {
				t.Fatalf("行 %d 列 %s，命名 %v，位置 %v，期望 %v", i, key, v, raw[i][key], expected)
			}
		}
	}
	*named[0]["n"].(*int) = 1000
	(*named[0]["b"].(*[]byte))[0] = 255
	testcheck.Requiref(t, *named[1]["n"].(*int) == 1 && (*named[1]["b"].(*[]byte))[0] == 1, "修改一行影响了其他行")
}

// Test执行错误属性 约束失败、空写入和缺少绑定的语句均不能产生额外记录。
func Test执行错误属性(t *testing.T) {
	db := testDB(t)
	qb := NewMySQL查询构建器(db).From("items")
	for _, name := range []string{"茶", "梨", "甲乙"} {
		if name != "茶" {
			if _, err := qb.Insert(H{"name": name}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.ExecRaw("INSERT INTO items (name) VALUES (?)", []any{name}); err == nil {
			t.Fatal("应返回唯一性错误")
		}
		if n, err := db.Count("SELECT COUNT(*) FROM items WHERE name=:name", H{"name": name}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
	if _, err := qb.Insert(nil); err == nil {
		t.Fatal("接受空插入")
	}
	if _, err := db.E更新("UPDATE items SET qty=:unknown", nil); err == nil {
		t.Fatal("接受缺失参数")
	}
}

// Test事务路径属性 连接池限制为一个连接。命名、位置、中文命令和构建器在事务内观察到同一状态，提交或回滚后与模型一致。
func Test事务路径属性(t *testing.T) {
	db := testDB(t)
	testcheck.Requiref(t, NewMysql数据库操作类().BeginTransaction() != nil, "未连接时接受事务")
	qb := NewMySQL查询构建器(db)
	expected := map[string]int{"茶": 2}
	for i := 0; i < 36; i++ {
		name := fmt.Sprintf("项%d", i)
		testcheck.NoError(t, db.E开始事务())
		testcheck.Requiref(t, db.BeginTransaction() != nil && db.Connect("not-a-dsn") != nil, "事务被新事务或连接覆盖")
		if i%2 == 0 {
			if _, err := db.E插入("INSERT INTO items (name,qty) VALUES (:name,:qty)", H{"name": name, "qty": i}); err != nil {
				t.Fatal(err)
			}
		} else if _, err := qb.From("items").Insert(H{"name": name, "qty": i}); err != nil {
			t.Fatal(err)
		}
		if n, err := qb.From("items").Where("name", "=", name).Update(H{"qty": i + 1}); n != 1 || err != nil {
			t.Fatal(n, err)
		}
		rows, err := db.Query("SELECT qty FROM items WHERE name=:name", H{"name": name})
		if err != nil || len(rows) != 1 || *rows[0]["qty"].(*int) != i+1 {
			t.Fatal(i, rows, err)
		}
		if n, err := db.ExecRaw("UPDATE items SET qty=qty+1 WHERE name=?", []any{name}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		if n, err := db.E更新("UPDATE items SET qty=qty+1 WHERE name=:name", H{"name": name}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		if item, err := qb.First(); err != nil || item["qty"] != i+3 {
			t.Fatal(item, err)
		}
		if n, err := qb.From("items").Count(); err != nil || int(n) != len(expected)+1 {
			t.Fatal(n, err)
		}
		if _, err := db.GetAllTableName(); err != nil {
			t.Fatal(err)
		}
		if info, err := db.GetTableInfo("items"); err != nil || info.Len() != 1 {
			t.Fatal("元数据未通过事务查询", err)
		}
		if i%3 == 0 {
			if i%2 == 0 {
				_, err = db.E删除("DELETE FROM items WHERE name=:name", H{"name": name})
			} else {
				_, err = qb.From("items").Where("name", "=", name).Delete()
			}
			testcheck.NoError(t, err)
		}
		if i%4 <= 1 {
			testcheck.NoError(t, db.E提交事务())
			if i%3 != 0 {
				expected[name] = i + 3
			}
		} else if err := db.E回滚事务(); err != nil {
			t.Fatal(err)
		}
		testcheck.Requiref(t, db.tx == nil && db.CommitTransaction() != nil && db.RollbackTransaction() != nil, "结束后仍有事务")
		all, err := db.QueryRaw("SELECT name,qty FROM items", nil)
		if err != nil || len(all) != len(expected) {
			t.Fatal(i, len(all), len(expected), err)
		}
		for _, row := range all {
			key := row["name"].(string)
			if qty, ok := expected[key]; !ok || qty != row["qty"] {
				t.Fatal(i, row, expected)
			}
		}
	}
}

// Test分页与条件绑定属性 数字字符串与整数等价，查询参数按 AND 组、OR 组排列，分页不影响计数。
func Test分页与条件绑定属性(t *testing.T) {
	db := testDB(t)
	for page := 1; page <= 20; page++ {
		for n := 1; n <= 20; n++ {
			expected := fmt.Sprintf(" LIMIT %d,%d", (page-1)*n, n)
			if LIMIT(strconv.Itoa(page), strconv.Itoa(n)) != expected || LIMIT(page, n) != expected {
				t.Fatal(page, n)
			}
			q := NewMySQL查询构建器(db).From("items").OrWhere("name", "=", "茶").Where("qty", ">", 1).Paginate(int64(n), int64(page))
			before, args := q.ToSQL()
			if !strings.HasSuffix(before, expected) || !reflect.DeepEqual(args, []any{1, "茶"}) {
				t.Fatal(before, args)
			}
			args[0] = 0
			count, err := q.Count()
			after, fresh := q.ToSQL()
			if count != 1 || err != nil || after != before || fresh[0] != 1 {
				t.Fatal(count, err, after, fresh)
			}
		}
	}
}

// Test位字段属性 驱动可能返回二进制字节、整数、布尔值或文本。只接受完整的布尔表示。
func Test位字段属性(t *testing.T) {
	var value bitValue
	for i := 0; i < 2; i++ {
		for _, input := range []any{[]byte{byte(i)}, int64(i), i == 1, strconv.Itoa(i), []byte(strconv.Itoa(i))} {
			if err := value.Scan(input); err != nil || bool(value) != (i == 1) {
				t.Fatalf("%T %v，结果 %t，错误 %v", input, input, value, err)
			}
		}
	}
	for _, input := range []any{nil, []byte{0, 1}, []byte{}, int64(2), []byte{0x02}, "invalid"} {
		if err := value.Scan(input); err == nil {
			t.Errorf("接受了无效位值 %T %v", input, input)
		}
	}
}

// Test命名绑定属性 命名和位置参数传入相同值应得到相同文本。参数中的引号、冒号和问号保持原样。
func Test命名绑定属性(t *testing.T) {
	db := testDB(t)
	for _, word := range []string{"茶", "O'Brien", "a?b::c", "a=:v", " 空 白 "} {
		args := H{"item.name": word, "v_2": "!", "empty": (*int)(nil)}
		named, err := db.Query("SELECT :item.name || :v_2 || :item.name AS val, :empty IS NULL AS absent, '::' AS colon, ':=' AS assign", args)
		testcheck.NoError(t, err)
		raw, err := db.QueryRaw("SELECT ? || ? || ? AS val, ? IS NULL AS absent, ':' AS colon, ':=' AS assign", []any{word, "!", word, nil})
		if err != nil || len(named) != 1 || !reflect.DeepEqual(named, raw) || named[0]["val"] != word+"!"+word {
			t.Fatalf("输入 %q，命名 %v，位置 %v，错误 %v", word, named, raw, err)
		}
	}
	// 位置参数语句中的双冒号不转义。
	rows, err := db.QueryRaw("SELECT '::' AS val", nil)
	if err != nil || len(rows) != 1 || rows[0]["val"] != "::" {
		t.Fatal(rows, err)
	}
}

// Test命名参数边界 校验驱动实际收到的语句，保留末尾标点、连续冒号和错误位置约定。
func Test命名参数边界(t *testing.T) {
	db := testDB(t)
	args := map[string]any{"n": 2, "n_": 3, "": 4}
	for _, tc := range []struct {
		text, want string
		values     []any
	}{
		{"SET @n := :n", "SET @n := ?", []any{2}},
		{"SELECT :::n", "SELECT :?", []any{2}},
		{"SELECT :n_, :n_", "SELECT ?, ?_", []any{3, 2}},
		{"SELECT :n.", "SELECT ?.", []any{2}},
		{"SELECT : ", "SELECT ? ", []any{4}},
		{"SELECT 1:", "SELECT 1", []any{}},
		{strings.Repeat(":n ", 300), strings.Repeat("? ", 300), slices.Repeat([]any{2}, 300)},
	} {
		_, statement, values, err := db.bind(tc.text, args)
		if err != nil || statement != tc.want || !reflect.DeepEqual(values, tc.values) {
			t.Errorf("输入 %q，得到 %q %v，错误 %v", tc.text, statement, values, err)
		}
	}
	const bad = "SELECT :missing, :n:other"
	if _, err := db.Query(bad, nil); err == nil || err.Error() != "unexpected `:` while reading named param at 19" {
		t.Fatalf("应先返回连续参数的格式错误，实际为 %v", err)
	}
}

// Test重连失败保留原连接 使用不存在的本地套接字，验证打开连接池后探测失败时仍能读取原表。
func Test重连失败保留原连接(t *testing.T) {
	db := testDB(t)
	socket := filepath.Join(t.TempDir(), "missing.sock")
	if err := db.Connect("unix(" + socket + ")/other"); err == nil {
		t.Fatal("未探测数据库连通性")
	}
	if tables, err := db.GetAllTableName(); err != nil || !reflect.DeepEqual(tables, []string{"items"}) {
		t.Fatalf("重连失败后原连接或库名已改变，表 %v，错误 %v", tables, err)
	}
}
