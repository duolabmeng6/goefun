package redis

import (
	"encoding/json"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/gomodule/redigo/redis"

	"github.com/duolabmeng6/goefun/v2/internal/cachedata"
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
				redis.DialDatabase(db),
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
		redis: redisPool,
	}
}

// Set 使用 SET 和 EX 保存 JSON 值，过期时间为正整数秒。返回编码或命令错误。
func (fc *Redis缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	return fc.set(key, value, 倒计时秒数, true)
}

// SetForever 使用不带过期参数的 SET 保存 JSON 值，覆盖时清除原有的过期时间。
func (fc *Redis缓存器) SetForever(key string, value any) error {
	return fc.set(key, value, math.MaxInt64, false)
}

// set 共用编码和连接管理。限时写入保持原有的 EX 参数，即使秒数无效也由 Redis 返回错误。
func (fc *Redis缓存器) set(key string, value any, 倒计时秒数 int64, limited bool) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	缓存数据 := cachedata.New(value, 倒计时秒数)
	内容, err := json.Marshal(缓存数据)
	if err != nil {
		return err
	}
	conn := fc.redis.Get()
	defer conn.Close()
	if limited {
		_, err = conn.Do("SET", key, 内容, "EX", 倒计时秒数)
	} else {
		_, err = conn.Do("SET", key, 内容)
	}
	return err
}

// Get 读取并解码 JSON 值，未命中、连接错误、格式错误或过期时返回错误。键由 Redis 按 EX 自动回收。
func (fc *Redis缓存器) Get(key string) (interface{}, error) {
	return fc.read(key, false)
}

// init 只为本后端登记保留整数的读法。
func init() { cachedata.Register((*Redis缓存器).read) }

// read 只读取一次，在解码时选择是否保留整数。
func (fc *Redis缓存器) read(key string, exact bool) (any, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	conn := fc.redis.Get()
	defer conn.Close()
	内容, err := redis.Bytes(conn.Do("GET", key))
	if err != nil {
		return nil, err
	}

	缓存数据, err := cachedata.Decode(内容, exact)
	if err != nil {
		return nil, err
	}
	if 缓存数据.Expired() {
		// Redis 会按 EX 自动回收。这里删除可能误删 GET 之后由其他连接续写的值。
		return nil, cachedata.ErrExpired
	}

	return 缓存数据.Data, nil
}

// IsMiss 判断读取错误是否表示 Redis 缺少该键或记录已过期。连接和命令错误不算未命中。
func (fc *Redis缓存器) IsMiss(err error) bool {
	return errors.Is(err, redis.ErrNil) || errors.Is(err, cachedata.ErrExpired)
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
