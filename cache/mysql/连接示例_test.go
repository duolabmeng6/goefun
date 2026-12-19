package mysql_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/cache/mysql"
)

// 演示无效连接串的失败行为，本例不会连接数据库。
func ExampleNewMysql缓存器() {
	defer func() { fmt.Println(recover() != nil) }()
	mysql.NewMysql缓存器("invalid-dsn")
	// Output:
	// true
}

// 使用无效连接串演示可恢复的错误，示例不会发起网络请求。
func ExampleE打开Mysql缓存器() {
	_, err := mysql.E打开Mysql缓存器("invalid-dsn")
	fmt.Println(err != nil)
	// Output:
	// true
}
