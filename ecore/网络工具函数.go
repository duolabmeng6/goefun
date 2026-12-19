package ecore

import (
	"fmt"
	"math/rand"
	"time"
)

// E取随机ip 生成点分十进制 IPv4 文本，每段在 50 到 254 之间。
//
// 该函数只构造文本，不验证地址是否可路由，也不访问该地址。
func E取随机ip() string {
	rand.Seed(time.Now().Unix())
	ip := fmt.Sprintf("%d.%d.%d.%d", E取随机数(50, 254), E取随机数(50, 254), E取随机数(50, 254), E取随机数(50, 254))
	return ip
}
