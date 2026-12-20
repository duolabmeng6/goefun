package redis_test

import (
	"fmt"
	"io"
	"net"
	"time"

	"github.com/gomodule/redigo/redis"

	rediscache "github.com/duolabmeng6/goefun/v2/cache/redis"
)

// localRedis 在回环地址处理本例用到的三种 Redis 命令。
// 测试客户端发送真正的 RESP 报文，数据只保留在本次会话中。
func localRedis() (string, func()) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	accepted := make(chan net.Conn, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, err := listener.Accept()
		accepted <- c
		if err != nil {
			return
		}
		defer c.Close()
		peer := redis.NewConn(c, 5*time.Second, 5*time.Second)
		values := make(map[string]string)
		for {
			args, err := redis.Strings(peer.Receive())
			if err != nil || len(args) < 2 {
				return
			}
			key := args[1]
			switch args[0] {
			case "SET":
				if len(args) != 3 && (len(args) != 5 || args[3] != "EX" || args[4] != "60") {
					io.WriteString(c, "-ERR expected EX 60\r\n")
					continue
				}
				values[key] = args[2]
				io.WriteString(c, "+OK\r\n")
			case "GET":
				if v, ok := values[key]; ok {
					fmt.Fprintf(c, "$%d\r\n%s\r\n", len(v), v)
				} else {
					io.WriteString(c, "$-1\r\n")
				}
			case "DEL":
				if _, ok := values[key]; ok {
					delete(values, key)
					io.WriteString(c, ":1\r\n")
				} else {
					io.WriteString(c, ":0\r\n")
				}
			default:
				io.WriteString(c, "-ERR unsupported command\r\n")
			}
		}
	}()
	return listener.Addr().String(), func() {
		listener.Close()
		if c := <-accepted; c != nil {
			c.Close()
		}
		<-done
	}
}

// 使用回环地址上的临时服务。从新缓存读取不存在的键。
func ExampleNewRedis缓存器() {
	address, closeServer := localRedis()
	defer closeServer()
	cache := rediscache.NewRedis缓存器(address, "", 0)
	defer cache.Close()
	_, err := cache.Get("absent")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 使用回环地址上的临时服务。写入有效期为 60 秒的值并回读。
func ExampleRedis缓存器_Set() {
	address, closeServer := localRedis()
	defer closeServer()
	cache := rediscache.NewRedis缓存器(address, "", 0)
	defer cache.Close()
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	value, err := cache.Get("name")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 梨
}

// 使用回环地址上的临时服务。检查错误后读取语言偏好。
func ExampleRedis缓存器_Get() {
	address, closeServer := localRedis()
	defer closeServer()
	cache := rediscache.NewRedis缓存器(address, "", 0)
	defer cache.Close()
	if err := cache.Set("lang", "zh", 60); err != nil {
		panic(err)
	}
	value, err := cache.Get("lang")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// zh
}

// 使用回环地址上的临时服务。删除后再次读取，确认键已不存在。
func ExampleRedis缓存器_Del() {
	address, closeServer := localRedis()
	defer closeServer()
	cache := rediscache.NewRedis缓存器(address, "", 0)
	defer cache.Close()
	if err := cache.Set("name", "梨", 60); err != nil {
		panic(err)
	}
	if err := cache.Del("name"); err != nil {
		panic(err)
	}
	_, err := cache.Get("name")
	fmt.Println(err != nil)
	// Output:
	// true
}

// 关闭尚未建立连接的池，不向外发起请求。
func ExampleRedis缓存器_Close() {
	c := rediscache.NewRedis缓存器("127.0.0.1:6379", "", 0)
	fmt.Println(c.Close() == nil)
	// Output:
	// true
}

// 在临时 Redis 服务上写入不带过期参数的值。
func ExampleRedis缓存器_SetForever() {
	address, stop := localRedis()
	defer stop()
	c := rediscache.NewRedis缓存器(address, "", 0)
	defer c.Close()
	if err := c.SetForever("单位", "米"); err != nil {
		panic(err)
	}
	value, err := c.Get("单位")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// 米
}

// 用临时 Redis 服务区分未命中和连接故障。
func ExampleRedis缓存器_IsMiss() {
	address, stop := localRedis()
	defer stop()
	c := rediscache.NewRedis缓存器(address, "", 0)
	defer c.Close()
	_, err := c.Get("城市")
	fmt.Println(c.IsMiss(err))
	// Output:
	// true
}
