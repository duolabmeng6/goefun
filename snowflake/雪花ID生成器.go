// Package snowflake 生成雪花 ID，并在整数和不同编码的文本之间转换。
//
// 用 [E创建] 为各节点分配不同编号，复用返回的生成器取得后续 ID。
// [EID到文本] 和 [E文本到ID] 应使用相同的编码格式。
package snowflake

import (
	"encoding/base64"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// EID编码格式 指定 ID 和文本之间的转换规则。
type EID编码格式 int

const (
	E文本    EID编码格式 = 0  // 十进制
	Base2  EID编码格式 = 2  // 二进制
	Base32 EID编码格式 = 32 // z-base-32 字母表
	Base36 EID编码格式 = 36 // 三十六进制
	Base58 EID编码格式 = 58 // Flickr Base58 字母表
	Base64 EID编码格式 = 64 // 十进制文本的标准 Base64 编码
)

// E雪花算法类 保存一个节点的雪花 ID 生成器。可由多个协程共享，复制后仍共用序号。
type E雪花算法类 struct {
	node *node
}

// node 以毫秒计时，低 22 位依次存放 10 位节点编号和 12 位毫秒内序号。
type node struct {
	mu       sync.Mutex
	epoch    time.Time
	number   int64
	millis   int64
	sequence int64
}

// E创建 用节点编号创建雪花 ID 生成器。有效编号为 0 到 1023，越界返回错误。
//
// 同一系统中同时运行的不同节点应分配不同编号。
func E创建(结点ID int64) (*E雪花算法类, error) {
	if 结点ID < 0 || 结点ID > 1023 {
		//lint:ignore ST1005 保留旧版节点编号错误的原文和大小写。
		return nil, errors.New("Node number must be between 0 and 1023")
	}
	// 将原有纪元定位在单调时钟上，避免节点运行期间校时导致 ID 重复。
	now := time.Now()
	epoch := now.Add(time.UnixMilli(1288834974657).Sub(now))
	return &E雪花算法类{node: &node{epoch: epoch, number: 结点ID}}, nil
}

// E取ID 返回此节点生成的下一个整数 ID。每毫秒最多生成 4096 个，序号用尽时等到下一毫秒。
func (e *E雪花算法类) E取ID() int64 {
	n := e.node
	for {
		n.mu.Lock()
		elapsed := time.Since(n.epoch)
		ms := elapsed.Milliseconds()
		if ms != n.millis {
			n.millis, n.sequence = ms, 0
		} else if n.sequence < 4095 {
			n.sequence++
		} else {
			// 等到下一毫秒后再竞争序号，等待期间不持锁。
			n.mu.Unlock()
			remaining := time.Millisecond - elapsed%time.Millisecond
			// 不足半毫秒时先让出处理器，避免短定时器跨过整毫秒。
			// 若让出后时钟没有前进，则用定时器等待。
			if remaining < time.Millisecond/2 {
				runtime.Gosched()
				if time.Since(n.epoch) > elapsed {
					continue
				}
			}
			time.Sleep(remaining)
			continue
		}
		id := n.millis<<22 | n.number<<12 | n.sequence
		n.mu.Unlock()
		return id
	}
}

// EID到文本 以指定编码返回 ID 的文本形式，未识别的格式使用十进制。
// [Base32] 和 [Base58] 仅接受非负 ID，传入负数会 panic。
func EID到文本(ID值 int64, 编码格式 EID编码格式) string {
	switch 编码格式 {
	case Base2, Base36:
		return strconv.FormatInt(ID值, int(编码格式))
	case Base32:
		return digits32.format(ID值)
	case Base58:
		return digits58.format(ID值)
	case Base64:
		return base64.StdEncoding.EncodeToString(strconv.AppendInt(nil, ID值, 10))
	default:
		return strconv.FormatInt(ID值, 10)
	}
}

// E文本到ID 按指定编码解析 ID，失败时返回 0 和错误，未识别的格式按十进制解析。
//
// [Base32] 和 [Base58] 沿用旧格式的宽松解析。空串表示 0，部分未知字节按零位处理，
// 溢出时只保留低 64 位。需要严格校验时可将非负结果重新编码并与原文比较。
func E文本到ID(ID文本 string, 编码格式 EID编码格式) (int64, error) {
	base := 10
	switch 编码格式 {
	case Base2, Base36:
		base = int(编码格式)
	case Base32:
		return digits32.parse(ID文本)
	case Base58:
		return digits58.parse(ID文本)
	case Base64:
		raw, err := base64.StdEncoding.DecodeString(ID文本)
		if err != nil {
			return 0, err
		}
		ID文本 = string(raw)
	}
	v, err := strconv.ParseInt(ID文本, base, 64)
	if err != nil {
		return 0, err
	}
	return v, nil
}

// alphabet 保存旧版整数编码的字母表及解析时允许的最小字节值。
type alphabet struct {
	digits  string
	first   byte
	invalid error
}

// 两种格式都按整数进制转换，保留既有字母顺序和错误提示。
var (
	digits32 = alphabet{"ybndrfg8ejkmcpqxot1uwisza345h769", ' ', errors.New("invalid base32")}
	digits58 = alphabet{"123456789abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ", '1', errors.New("invalid base58")}
)

// format 用字母表表示非负整数。63 位数最多用 13 个三十二进制位。
func (a alphabet) format(id int64) string {
	if id < 0 {
		panic("snowflake: Base32 和 Base58 不支持负数 ID")
	}
	var buf [13]byte
	base := int64(len(a.digits))
	for i := len(buf) - 1; ; i-- {
		buf[i] = a.digits[id%base]
		id /= base
		if id == 0 {
			return string(buf[i:])
		}
	}
}

// parse 拒绝小于 first 的字节，其余未收录的字节各占一个零位。
func (a alphabet) parse(text string) (int64, error) {
	var id int64
	for i := 0; i < len(text); i++ {
		if text[i] < a.first {
			return 0, a.invalid
		}
		id *= int64(len(a.digits))
		if n := strings.IndexByte(a.digits, text[i]); n >= 0 {
			id += int64(n)
		}
	}
	return id, nil
}
