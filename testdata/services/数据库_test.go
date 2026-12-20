// Package services 由 scripts/check-services.sh 在独立的临时服务上验证真实驱动。
package services

import (
	"database/sql"
	"errors"
	"math"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	redigo "github.com/gomodule/redigo/redis"

	"github.com/duolabmeng6/goefun/v2/cache"
	mysqlcache "github.com/duolabmeng6/goefun/v2/cache/mysql"
	"github.com/duolabmeng6/goefun/v2/cache/redis"
	"github.com/duolabmeng6/goefun/v2/database/mysql"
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
	return mysqlDSN(t, "goefun", os.Getenv("MYSQL_PASSWORD"))
}

// mysqlDSN 只与测试容器通信，允许比较建表用户和读写用户的权限。
func mysqlDSN(t *testing.T, user, password string) string {
	t.Helper()
	return user + ":" + password + "@tcp(" + address(t, "GOEFUN_TEST_MYSQL") + ")/goefun_ci?parseTime=true&timeout=5s&readTimeout=5s&writeTimeout=5s"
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

// Test真实缓存到期属性 交替写入极长和已过期的 MySQL 记录，直接核对 Redis 服务端实际设置的有效期。
func Test真实缓存到期属性(t *testing.T) {
	store, err := mysqlcache.E打开Mysql缓存器(dsn(t))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, ttl := range []int64{math.MaxInt64, -1, 60, math.MinInt64, math.MaxInt64} {
		if err := store.Set("ttl", "续写", ttl); err != nil {
			t.Fatal(err)
		}
		v, err := store.Get("ttl")
		if ttl < 0 && (v != nil || err == nil) || ttl > 0 && (v != "续写" || err != nil) {
			t.Fatalf("MySQL 有效期 %d，得到 %v %v", ttl, v, err)
		}
	}
	// 模拟刚从旧表补齐 end_time 列的过期记录，另一个键不能受影响。
	db, err := sql.Open("mysql", dsn(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO ecache(k,v) VALUES(?,?)`, "旧记录", `{"Data":"旧值","EndTime":1}`); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"缓存已过期", "缓存不存在"} {
		if got, err := store.Get("旧记录"); got != nil || err == nil || err.Error() != want {
			t.Fatalf("MySQL 旧记录期望 %s，得到 %v 和 %v", want, got, err)
		}
		if got, err := store.Get("ttl"); err != nil || got != "续写" {
			t.Fatalf("MySQL 其他键被改动 %v 和 %v", got, err)
		}
	}
	addr := address(t, "GOEFUN_TEST_REDIS")
	conn, err := redigo.Dial("tcp", addr, redigo.DialConnectTimeout(5*time.Second), redigo.DialReadTimeout(5*time.Second), redigo.DialWriteTimeout(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := redis.NewRedis缓存器(addr, "", 0)
	defer client.Close()
	for _, ttl := range []int64{120, 60, 600} {
		if err := client.Set("ttl", "续写", ttl); err != nil {
			t.Fatal(err)
		}
		if got, err := redigo.Int64(conn.Do("TTL", "ttl")); err != nil || got <= 0 || got > ttl {
			t.Fatalf("Redis 有效期 %d，得到 %d %v", ttl, got, err)
		}
	}
	if client.Set("ttl", "无效", 0) == nil {
		t.Fatal("Redis 接受了零秒有效期")
	}
	if got, err := client.Get("ttl"); err != nil || got != "续写" {
		t.Fatalf("Redis 失败后得到 %v %v", got, err)
	}
	// 模拟本机时钟领先时读到的记录，仍有服务端有效期。不能直接 DEL 导致续期键丢失。
	const record = `{"DataType":"string","Data":"旧值","EndTime":1}`
	if _, err := conn.Do("SET", "skew", record, "EX", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := client.Get("skew"); v != nil || err == nil {
		t.Fatal("接受了本地已过期记录")
	}
	if got, err := redigo.String(conn.Do("GET", "skew")); err != nil || got != record {
		t.Fatal("读取过期记录删除了服务端数据")
	}
}

// Test真实空日期属性 同时读取三类可空日期，按位枚举所有空值组合，最后回到全空。
func Test真实空日期属性(t *testing.T) {
	db := mysql.NewMysql数据库操作类()
	if err := db.Connect(dsn(t)); err != nil {
		t.Fatal(err)
	}
	defer db.E关闭数据库()
	if _, err := db.ExecRaw("CREATE TABLE dates (n INT PRIMARY KEY,d DATE NULL,dt DATETIME(6) NULL,ts TIMESTAMP(6) NULL)", nil); err != nil {
		t.Fatal(err)
	}
	const insert = `INSERT INTO dates VALUES(?,
 IF(?, '2024-02-29', NULL),
 IF(?, '2024-02-29 12:34:56.123456', NULL),
 IF(?, '2024-02-29 23:59:59.000001', NULL))`
	for i := 0; i <= 8; i++ {
		if _, err := db.ExecRaw(insert, []any{i, i & 1, i & 2, i & 4}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.QueryRaw("SELECT d,dt,ts FROM dates ORDER BY n", nil)
	if err != nil || len(rows) != 9 {
		t.Fatalf("得到 %d 行，错误 %v", len(rows), err)
	}
	for i, row := range rows {
		for bit, col := range []string{"d", "dt", "ts"} {
			var want any
			if i&(1<<bit) != 0 {
				want = []string{"2024-02-29T00:00:00Z", "2024-02-29T12:34:56.123456Z", "2024-02-29T23:59:59.000001Z"}[bit]
			}
			if v, ok := row[col]; !ok || v != want {
				t.Fatalf("组合 %03b 列 %s，存在 %t，得到 %v，期望 %v", i, col, ok, v, want)
			}
		}
	}
}

// Test真实缓存管理器 通过同一管理器选择 MySQL、Redis，核对同名键隔离及 Redis 永久覆盖。
func Test真实缓存管理器(t *testing.T) {
	db, err := mysqlcache.E打开Mysql缓存器(dsn(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	addr := address(t, "GOEFUN_TEST_REDIS")
	client := redis.NewRedis缓存器(addr, "", 0)
	defer client.Close()
	m := cache.New缓存管理器("mysql")
	if err := m.SetStorage("mysql", db); err != nil {
		t.Fatal(err)
	}
	if err := m.SetStorage("redis", client); err != nil {
		t.Fatal(err)
	}
	r := m.GetStorage("redis")
	const key = "切换"
	if err := m.Set(key, "数据库"); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.Exists(key); ok || err != nil {
		t.Fatal(ok, err)
	}
	conn, err := redigo.Dial("tcp", addr, redigo.DialConnectTimeout(5*time.Second), redigo.DialReadTimeout(5*time.Second), redigo.DialWriteTimeout(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, ttl := range [][]int64{{60}, nil, {60}, {0}} {
		if err := r.Set(key, nil, ttl...); err != nil {
			t.Fatal(err)
		}
		if ok, err := r.Exists(key); !ok || err != nil {
			t.Fatal("未命中 nil", ok, err)
		}
		got, err := redigo.Int64(conn.Do("TTL", key))
		limited := len(ttl) == 1 && ttl[0] > 0
		if err != nil || limited && (got <= 0 || got > 60) || !limited && got != -1 {
			t.Fatalf("Redis 有效期 %v 得到 %d，错误 %v", ttl, got, err)
		}
	}
	if err := r.Delete(key); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.Exists(key); ok || err != nil {
		t.Fatal(ok, err)
	}
	if v, err := m.Get(key); err != nil || v != "数据库" {
		t.Fatal(v, err)
	}
	if err := m.Delete(key); err != nil {
		t.Fatal(err)
	}
	if ok, err := m.Exists(key); ok || err != nil {
		t.Fatal(ok, err)
	}
}

// Test真实MySQL自定义缓存表 检查默认表、中文表与保留字表的隔离，重新打开后应仍可覆盖原键。
func Test真实MySQL自定义缓存表(t *testing.T) {
	m := cache.New缓存管理器("ecache")
	for _, name := range []string{"ecache", "订单_项目1", "select", "cache"} {
		c, err := mysqlcache.E打开Mysql缓存表(dsn(t), name)
		if err != nil {
			t.Fatal(name, err)
		}
		defer c.Close()
		if err = m.SetStorage(name, c); err != nil {
			t.Fatal(err)
		}
		if err = m.GetStorage(name).Set("同名", name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"ecache", "订单_项目1", "select", "cache"} {
		c, err := mysqlcache.E打开Mysql缓存表(dsn(t), name)
		if err != nil {
			t.Fatal(name, err)
		}
		defer c.Close()
		if v, err := c.Get("同名"); err != nil || v != name {
			t.Fatal(name, v, err)
		}
		if err = c.Set("同名", "更新", 60); err != nil {
			t.Fatal(err)
		}
		if v, err := m.GetStorage(name).Get("同名"); err != nil || v != "更新" {
			t.Fatal(name, v, err)
		}
		if err = c.Set("同名", "过期", -1); err != nil {
			t.Fatal(err)
		}
		if ok, err := m.GetStorage(name).Exists("同名"); ok || err != nil {
			t.Fatal(name, ok, err)
		}
	}
}

// Test自定义表保护 错误的列、前缀唯一索引、组合键和其他唯一约束都不允许接管。
func Test自定义表保护(t *testing.T) {
	db, err := sql.Open("mysql", dsn(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i, columns := range []string{
		"remark text",
		"k varchar(191),v longtext,end_time bigint",
		"k varchar(191),v longtext,end_time bigint, UNIQUE(k(3))",
		"k varchar(191),v longtext,end_time bigint, UNIQUE(k,end_time)",
		"k varchar(191) PRIMARY KEY,v longtext,end_time bigint UNIQUE",
		"k varchar(191) PRIMARY KEY,v longtext,end_time int",
	} {
		table := "biz" + strconv.Itoa(i)
		if _, err := db.Exec("CREATE TABLE " + table + " (" + columns + ")"); err != nil {
			t.Fatal(err)
		}
		var before, after string
		if err = db.QueryRow("SHOW CREATE TABLE "+table).Scan(&table, &before); err != nil {
			t.Fatal(err)
		}
		if c, err := mysqlcache.E打开Mysql缓存表(dsn(t), table); err == nil || c != nil {
			t.Fatal("接受了非缓存表", table)
		}
		if err = db.QueryRow("SHOW CREATE TABLE "+table).Scan(&table, &after); err != nil || before != after {
			t.Fatal("原表被修改", table, err)
		}
	}
}

// Test已有MySQL表权限 无建表权限的应用仍能使用已准备好的自定义缓存表。
func Test已有MySQL表权限(t *testing.T) {
	owner, err := mysqlcache.E打开Mysql缓存表(dsn(t), "prepared")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if err = owner.Set("订单", "甲", 60); err != nil {
		t.Fatal(err)
	}
	rw := mysqlDSN(t, "cache_rw", os.Getenv("GOEFUN_TEST_MYSQL_RW_PASSWORD"))
	if c, err := mysqlcache.E打开Mysql缓存表(rw, "forbidden"); c != nil || err == nil {
		t.Fatal("测试用户不应能建表")
	}
	c, err := mysqlcache.E打开Mysql缓存表(rw, "prepared")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if v, err := c.Get("订单"); err != nil || v != "甲" {
		t.Fatal(v, err)
	}
	if err := c.Set("订单", "乙", 60); err != nil {
		t.Fatal(err)
	}
	if v, err := owner.Get("订单"); err != nil || v != "乙" {
		t.Fatal(v, err)
	}
	if err = c.Del("订单"); err != nil {
		t.Fatal(err)
	}
	if _, err = owner.Get("订单"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatal(err)
	}
}
