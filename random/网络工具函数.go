package random

import "strconv"

// E取随机ip 生成点分十进制 IPv4 文本，每段在 50 到 254 之间。
//
// 该函数只构造文本，不验证地址是否可路由，也不访问该地址。
func E取随机ip() string {
	var buf [15]byte
	out := strconv.AppendInt(buf[:0], int64(E取随机数(50, 254)), 10)
	for i := 1; i < 4; i++ {
		out = strconv.AppendInt(append(out, '.'), int64(E取随机数(50, 254)), 10)
	}
	return string(out)
}
