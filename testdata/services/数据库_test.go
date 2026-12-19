// Package services 由 scripts/check-services.sh 在独立的临时服务上验证真实驱动。
package services

import (
	"net"
	"os"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v3/cache"
	mysqlcache "github.com/duolabmeng6/goefun/v3/cache/mysql"
	"github.com/duolabmeng6/goefun/v3/cache/redis"
	"github.com/duolabmeng6/goefun/v3/database/mysql"
)

// address 只接受测试脚本传入的 IPv4 回环地址，拒绝默认端口和其他主机。
func address(t *testing.T, key string) string {
	t.Helper()
	addr := os.Getenv(key)
	host, port, err := net.SplitHostPort(addr)
	n, e := strconv.Atoi(port)
	if err != nil || e != nil || host != "127.0.0.1" || n < 1024 || n > 65535 || n == 3306 || n == 6379 {
		t.Fatal("请通过 bash scripts/check-services.sh 启动临时服务")
	}
	return addr
}

// dsn 使用临时库、独立用户及有限超时。
func dsn(t *testing.T) string {
	t.Helper()
	return "goefun:" + os.Getenv("MYSQL_PASSWORD") + "@tcp(" + address(t, "GOEFUN_TEST_MYSQL") + ")/goefun_ci?parseTime=true&timeout=5s&readTimeout=5s&writeTimeout=5s"
}

// Test真实事务属性 用 MySQL 验证不同绑定方式在事务内读到的行数和事务结束后保留的行数。
func Test真实事务属性(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if err := db.Connect(dsn(t)); err != nil {
		t.Fatal(err)
	}
	defer db.E关闭数据库()
	if _, err := db.ExecRaw("CREATE TABLE items (id INT PRIMARY KEY, name VARCHAR(80), qty INT NOT NULL) ENGINE=InnoDB", nil); err != nil {
		t.Fatal(err)
	}
	info, err := db.GetTableInfo("items")
	if err != nil || info.Len() != 3 {
		t.Fatal("读取元数据失败", err)
	}
	expected := 0
	for i := 0; i < 12; i++ {
		if err := db.BeginTransaction(); err != nil {
			t.Fatal(err)
		}
		q := mysql.NewMySQL查询构建器(db).From("items")
		if _, err := q.Insert(mysql.H{"id": i, "name": "商品", "qty": 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.E更新("UPDATE items SET qty=:qty WHERE id=:id", mysql.H{"qty": i + 1, "id": i}); err != nil {
			t.Fatal(err)
		}
		n, err := q.Count()
		if err != nil || int(n) != expected+1 {
			t.Fatal("事务内计数错误", i, n, err)
		}
		if i%3 == 0 {
			err = db.E回滚事务()
		} else {
			err = db.E提交事务()
			expected++
		}
		if err != nil {
			t.Fatal(err)
		}
		rows, err := db.Query("SELECT id,qty FROM items ORDER BY id", nil)
		if err != nil || len(rows) != expected {
			t.Fatal("事务外计数错误", i, len(rows), err)
		}
		for j, row := range rows {
			id := *row["id"].(*int)
			if id != j/2*3+j%2+1 || *row["qty"].(*int) != id+1 {
				t.Fatal("行值不独立", i, j, id)
			}
		}
	}
}

// Test真实缓存属性 同一键反复覆盖，删除一个键不能影响另一个键。后端由测试脚本临时创建。
func Test真实缓存属性(t *testing.T) {
	sqlStore, err := mysqlcache.E打开Mysql缓存器(dsn(t))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()
	redisStore := redis.NewRedis缓存器(address(t, "GOEFUN_TEST_REDIS"), "", 0)
	defer redisStore.Close()
	for name, store := range map[string]cache.E缓存接口{"mysql": sqlStore, "redis": redisStore} {
		t.Run(name, func(t *testing.T) {
			if err := store.Set("keep", "保留", 120); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 30; i++ {
				text := "第" + strconv.Itoa(i) + "次"
				if err := store.Set("update", text, 120); err != nil {
					t.Fatal(err)
				}
				if v, e := store.Get("update"); e != nil || v != text {
					t.Fatal(i, v, e)
				}
			}
			if err := store.Del("update"); err != nil {
				t.Fatal(err)
			}
			if _, err := store.Get("update"); err == nil {
				t.Fatal("已删除的键仍可读取")
			}
			if v, e := store.Get("keep"); e != nil || v != "保留" {
				t.Fatal(v, e)
			}
		})
	}
}

// Test真实列类型属性 在真实驱动上检查多行数值、位、日期和二进制列，兼顾两种查询的返回类型。
func Test真实列类型属性(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if err := db.Connect(dsn(t)); err != nil {
		t.Fatal(err)
	}
	defer db.E关闭数据库()
	if _, err := db.ExecRaw("CREATE TABLE samples (n INT PRIMARY KEY, price DOUBLE, flag BIT(1), payload BLOB, placed DATE)", nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		if _, err := db.ExecRaw("INSERT INTO samples VALUES(?,?,?,?,?)", []any{i, float64(i) / 2, i % 2, []byte{byte(i), 255}, "2026-12-19"}); err != nil {
			t.Fatal(err)
		}
	}
	plain, err := db.QueryRaw("SELECT * FROM samples ORDER BY n", nil)
	if err != nil {
		t.Fatal(err)
	}
	named, err := db.Query("SELECT * FROM samples ORDER BY n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 12 || len(named) != 12 {
		t.Fatal(len(plain), len(named))
	}
	for i, row := range plain {
		alt := named[i]
		if row["n"] != i || row["price"] != float64(i)/2 || row["flag"] != (i%2 == 1) || row["placed"] != "2026-12-19T00:00:00Z" || row["payload"].([]byte)[0] != byte(i) ||
			*alt["n"].(*int) != i || *alt["price"].(*float64) != float64(i)/2 || *alt["flag"].(*bool) != (i%2 == 1) || alt["placed"] != "2026-12-19" || (*alt["payload"].(*[]byte))[0] != byte(i) {
			t.Fatalf("第 %d 行类型或值错误 %v %v", i, row, alt)
		}
	}
}
