package redis

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"

	"github.com/duolabmeng6/goefun/v3/datetime"
	"github.com/duolabmeng6/goefun/v3/internal/cachedata"
)

// Redis缓存器 通过连接池读写具有过期时间的 Redis 键。
type Redis缓存器 struct {
	互斥锁   sync.Mutex
	redis *redis.Pool
}

// NewRedis缓存器 按主机端口、密码和数据库编号创建 Redis 连接池。首次执行命令时建立连接，连接与读写超时均为 240 秒。
func NewRedis缓存器(link string, password string, db int) *Redis缓存器 {
	redisPool := &redis.Pool{
		MaxIdle:     100,
		MaxActive:   0,
		IdleTimeout: 240 * time.Second,
		Wait:        true,
		Dial: func() (redis.Conn, error) {
			con, err := redis.Dial("tcp", link,
				redis.DialPassword(password),
				redis.DialDatabase(int(db)),
				redis.DialConnectTimeout(240*time.Second),
				redis.DialReadTimeout(240*time.Second),
				redis.DialWriteTimeout(240*time.Second))
			if err != nil {
				return nil, err
			}
			return con, nil
		},
	}

	return &Redis缓存器{
		互斥锁:   sync.Mutex{},
		redis: redisPool,
	}
}

// Set 使用 SET 和 EX 保存 JSON 值，过期时间为正整数秒。返回编码或命令错误。
func (fc *Redis缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	缓存数据 := &cachedata.Record{
		DataType: fmt.Sprintf("%T", value),
		Data:     value,
		EndTime:  datetime.E取时间戳() + 倒计时秒数,
	}
	内容, err := json.Marshal(缓存数据)
	if err != nil {
		return err
	}
	// 保存到数据库中
	conn := fc.redis.Get()
	defer conn.Close()
	_, err = conn.Do("SET", key, string(内容), "EX", 倒计时秒数)
	if err != nil {
		return err
	}

	return nil
}

// Get 读取并解码 JSON 值，未命中、连接错误、格式错误或过期时返回错误。过期时尝试删除键。
func (fc *Redis缓存器) Get(key string) (interface{}, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	// 从数据库中获取
	conn := fc.redis.Get()
	defer conn.Close()
	内容, err := redis.Bytes(conn.Do("GET", key))
	if err != nil {
		return nil, err
	}

	缓存数据 := &cachedata.Record{}
	err = json.Unmarshal(内容, 缓存数据)
	if err != nil {
		return nil, err
	}
	if 缓存数据.EndTime < datetime.E取时间戳() {
		// 删除数据库中的key
		_, _ = conn.Do("DEL", key)

		return nil, errors.New("缓存已过期")
	}

	return 缓存数据.Data, nil
}

// Del 向 Redis 发送 DEL 命令，返回连接或执行错误。键不存在时也可能成功。
func (fc *Redis缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 删除数据库中的key
	conn := fc.redis.Get()
	defer conn.Close()
	_, err := conn.Do("DEL", key)
	if err != nil {
		return err
	}

	return nil
}

// Close 关闭连接池，释放空闲连接。关闭后命令将返回错误。
func (fc *Redis缓存器) Close() error { return fc.redis.Close() }
