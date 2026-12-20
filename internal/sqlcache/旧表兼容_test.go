package sqlcache

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// Test旧缓存表迁移 检查第二代的唯一索引、旧数据和扩展列，补列后仍能覆盖同一键。
func Test旧缓存表迁移(t *testing.T) {
	for _, tc := range []struct {
		name, extra string
		hasValue    bool
	}{
		{"完整", ", v text, end_time integer", true},
		{"缺到期时间", ", v text", true},
		{"缺值", ", end_time integer", false},
		{"只含键和扩展列", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dsn := filepath.Join(t.TempDir(), "缓存.db")
			db, err := sql.Open("sqlite3", dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = db.Exec("CREATE TABLE ecache (k text PRIMARY KEY, remark text" + tc.extra + "); CREATE UNIQUE INDEX idx_ecache_key ON ecache(k)"); err != nil {
				t.Fatal(err)
			}
			if _, err = db.Exec("INSERT INTO ecache(k,remark) VALUES('共享','保留')"); err != nil {
				t.Fatal(err)
			}
			if tc.hasValue {
				if _, err = db.Exec(`UPDATE ecache SET v='{"DataType":"string","Data":"中文","EndTime":9223372036854775807}'`); err != nil {
					t.Fatal(err)
				}
			}
			c, err := Open("sqlite3", dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			v, err := c.Get("共享")
			if tc.hasValue != (err == nil) || (tc.hasValue && v != "中文") || (!tc.hasValue && v != nil) {
				t.Fatalf("旧值 %v，错误 %v", v, err)
			}
			if err := c.Set("共享", "现在", math.MaxInt64); err != nil {
				t.Fatal(err)
			}
			var remark string
			var end int64
			if err := db.QueryRow("SELECT remark,end_time FROM ecache INDEXED BY idx_ecache_key WHERE k='共享'").Scan(&remark, &end); err != nil || remark != "保留" || end != math.MaxInt64 {
				t.Fatalf("扩展列 %q，到期时间 %d，错误 %v", remark, end, err)
			}
			readonly, err := Open("sqlite3", "file:"+dsn+"?mode=ro")
			if err != nil {
				t.Fatal(err)
			}
			defer readonly.Close()
			if v, err := readonly.Get("共享"); err != nil || v != "现在" {
				t.Fatalf("只读得到 %v，错误 %v", v, err)
			}
			if err := readonly.Set("共享", "改写", 60); err == nil {
				t.Errorf("只读写入 %v", err)
			}
		})
	}
}

// Test缺键列迁移 为新添的缓存键建立唯一索引，旧行仍可保留空键。
func Test缺键列迁移(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "旧表.db")
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE ecache (remark text); INSERT INTO ecache VALUES ('甲'), ('乙')"); err != nil {
		t.Fatal(err)
	}
	c, err := Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, value := range []string{"旧", "新"} {
		if err := c.Set("订单", value, 60); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := c.Get("订单"); err != nil || got != "新" {
		t.Fatalf("覆盖 %v，错误 %v", got, err)
	}
	var count, old int
	if err := db.QueryRow("SELECT COUNT(*),COUNT(remark) FROM ecache WHERE k IS NULL").Scan(&count, &old); err != nil || count != 2 || old != 2 {
		t.Fatalf("旧行 %d，备注 %d，错误 %v", count, old, err)
	}
}

// Test迁移失败回滚 模拟索引名冲突，补列不能留下无法按键覆盖的半成品。
func Test迁移失败回滚(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "冲突.db")
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE ecache (remark text); CREATE INDEX ecache_key ON ecache(remark)"); err != nil {
		t.Fatal(err)
	}
	if c, err := Open("sqlite3", dsn); err == nil || c != nil {
		t.Fatalf("冲突时得到 %v，错误 %v", c, err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('ecache')").Scan(&count); err != nil || count != 1 {
		t.Fatalf("剩余列 %d，错误 %v", count, err)
	}
}

// TestMySQL打开失败 连接不存在的临时套接字，打开阶段就应报告错误。
func TestMySQL打开失败(t *testing.T) {
	dsn := "goefun@unix(" + filepath.Join(t.TempDir(), "missing.sock") + ")/cache?timeout=1s"
	if c, err := Open("mysql", dsn); err == nil || c != nil {
		t.Fatalf("无效地址得到 %v，错误 %v", c, err)
	}
}

// Test旧记录过期清理 旧表补列后到期列为 NULL，过期项只报告一次，存活项仍可读取和续期。
func Test旧记录过期清理(t *testing.T) {
	path := filepath.Join(t.TempDir(), "旧缓存.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE ecache(k text primary key,v text);
		INSERT INTO ecache(k,v) VALUES
			('过期','{"Data":"甲","EndTime":1}'),
			('保留','{"Data":"乙","EndTime":9223372036854775807}');`); err != nil {
		t.Fatal(err)
	}
	c, err := Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, want := range []string{"缓存已过期", "缓存不存在"} {
		if got, err := c.Get("过期"); got != nil || err == nil || err.Error() != want {
			t.Fatalf("期望 %s，得到 %v 和 %v", want, got, err)
		}
		if got, err := c.Get("保留"); err != nil || got != "乙" {
			t.Fatalf("旧值 %v，错误 %v", got, err)
		}
	}
	if err := c.Set("过期", "丙", 60); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Get("过期"); err != nil || got != "丙" {
		t.Fatalf("续期后值 %v，错误 %v", got, err)
	}
}
