package cache_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v3/cache"
	"gorm.io/gorm/logger"
)

// 演示无效连接串的失败行为，本例不会连接数据库。
func ExampleNewMysql缓存器() {
	previous := logger.Default
	defer func() { logger.Default = previous }()
	logger.Default = logger.Discard
	defer func() { fmt.Println(recover() != nil) }()
	cache.NewMysql缓存器("invalid-dsn")
	// Output:
	// true
}
