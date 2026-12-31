package sqlcache

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	_ "github.com/mattn/go-sqlite3"
)

// Test读写更新 用真实的 SQLite 表检查列名、条件更新、过期清理和错误。
func Test读写更新(t *testing.T) {
	db := testcheck.Result(Open("sqlite3", ":memory:")).Must(t)
	defer db.Close()
	testcheck.Requiref(t, testcheck.ErrOf(db.Get("miss", false)) != nil, "未命中时应返回错误")
	testcheck.NoError(t, db.Set("a", "旧", -10))
	testcheck.NoError(t, db.Set("b", "乙", 60))
	testcheck.NoError(t, db.Set("a", "新", 60))
	testcheck.Result(db.Get("a", false)).Require(t, "新", "覆盖")
	testcheck.Result(db.Get("b", false)).Require(t, "乙", "独立键")
	testcheck.NoError(t, db.Set("a", 0, -10))
	if _, err := db.Get("a", false); err == nil || !strings.Contains(err.Error(), "过期") {
		t.Fatalf("过期 %v", err)
	}
	if _, err := db.Get("a", false); err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("清理 %v", err)
	}
	testcheck.NoError(t, db.Del("b"))
	testcheck.Requiref(t, db.Set("x", make(chan int), 10) != nil, "无法编码的值应返回错误")
	testcheck.Result(db.db.Exec("INSERT INTO ecache(k,v) VALUES(?,?)", "x", "{")).Must(t)
	testcheck.Requiref(t, testcheck.ErrOf(db.Get("x", false)) != nil, "损坏记录应返回错误")
	testcheck.NoError(t, db.Close())
	testcheck.Requiref(t, db.Del("x") != nil, "连接关闭后应报告错误")
}

// Test触发器失败回滚 验证 SQLite 在行已变更后报告失败时，缓存仍保持调用前的值。
func Test触发器失败回滚(t *testing.T) {
	for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
		t.Run(op, func(t *testing.T) {
			s := testcheck.Result(Open("sqlite3", ":memory:")).Must(t)
			defer s.Close()
			if op != "INSERT" {
				testcheck.NoError(t, s.Set("单号", "待取", 60))
			}
			testcheck.Result(s.db.Exec("CREATE TRIGGER reject AFTER " + op + " ON ecache BEGIN SELECT RAISE(FAIL, '拒绝更改'); END")).Must(t)
			var err error
			if op == "DELETE" {
				err = s.Del("单号")
			} else {
				err = s.Set("单号", "已取", 60)
			}
			testcheck.Requiref(t, err != nil && strings.Contains(err.Error(), "拒绝更改"), "未返回触发器错误 %v", err)
			if op == "INSERT" {
				testcheck.RequireErrorIs(t, testcheck.ErrOf(s.Get("单号", false)), cachedata.ErrNotFound)
			} else {
				testcheck.Result(s.Get("单号", false)).Require(t, "待取", "撤销更改")
			}
		})
	}
}

// Test语句复用上限 先绑定大键和大记录，然后用小键预热，再次确认大参数不会留在驱动中。
func Test语句复用上限(t *testing.T) {
	s := testcheck.Result(Open("sqlite3", ":memory:")).Must(t)
	defer s.Close()
	big := strings.Repeat("长", 1400)
	testcheck.NoError(t, s.Set(big, "待取", 60))
	testcheck.Result(s.Get(big, false)).Require(t, "待取", "长键")
	testcheck.NoError(t, s.Del(big))
	testcheck.NoError(t, s.Set("短", big, 60))
	testcheck.Requiref(t, s.upsert.stmt == nil && s.read.stmt == nil && s.remove.stmt == nil, "长参数不应预编译")
	testcheck.Result(s.Get("短", false)).Require(t, big, "长值")
	testcheck.NoError(t, s.Set("短", "已取", 60))
	testcheck.Requiref(t, s.read.stmt != nil && s.upsert.stmt != nil, "短参数应复用")
	testcheck.Requiref(t, s.prepare(&s.read, big) == nil && s.prepare(&s.upsert, "短", big, 60) == nil, "预热后仍需绕过长参数")
}

// 示例使用独立的内存数据库，退出时释放资源。
func ExampleOpen() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c != nil)
	// Output:
	// true
}

// 写入后覆盖原值。
func ExampleStore_Set() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c.Set("颜色", "红", 60) == nil, c.Set("颜色", "蓝", 60) == nil)
	// Output:
	// true true
}

// 在值过期前读取。
func ExampleStore_Get() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	if err := c.Set("颜色", "蓝", 60); err != nil {
		panic(err)
	}
	value, err := c.Get("颜色", false)
	fmt.Println(value, err)
	// Output:
	// 蓝 <nil>
}

// 删除不存在的记录也成功。
func ExampleStore_Del() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println(c.Del("颜色") == nil)
	// Output:
	// true
}

// 手动关闭连接池。
func ExampleStore_Close() {
	c, err := Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Close() == nil)
	// Output:
	// true
}
