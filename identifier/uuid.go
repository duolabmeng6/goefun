package identifier

import (
	"crypto/rand"
	"sync"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/uuid"
)

// E取UUID 返回随机生成的第 4 版 UUID，文本包含四个连字符。底层随机源失败时可能 panic。
func E取UUID() string {
	return uuid.New()
}

// shortAlphabet 固定历史默认字母表的顺序。同一个低五位值有两个可选字符。
const shortAlphabet = "gzmZM7VINvOFcpho01x-fYPs8Q_urjq6RkiWGn4SHDdK5t2TAJbaBLEyUwlX9C3e"

// shortIDs 在进程内为同一毫秒的多个请求分配不同序号。
var shortIDs struct {
	sync.Mutex
	last, count uint
}

// E取短Id 生成适合普通记录的短标识。前八位记录毫秒，第九位为默认节点 0，同毫秒内的后续标识追加序号。
//
// 生成失败时返回空串。标识只在当前进程内计数，不适合用作口令或跨节点的唯一键。
func E取短Id() string {
	// 沿用 2016 年元旦 UTC 起算的本机字长毫秒数。读取时间与分配序号必须在同一把锁内。
	shortIDs.Lock()
	ms := uint(time.Now().UnixMilli() - 1451606400000)
	if ms != shortIDs.last {
		shortIDs.last, shortIDs.count = ms, 0
	}
	count := shortIDs.count
	shortIDs.count++
	shortIDs.Unlock()

	if uint64(ms) >= 1<<40 {
		return ""
	}
	var buf [9]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return ""
	}
	// 时间按低位在前写八组，第九组的低五位恒为零。序号每组用满六位。
	for i, b := range buf {
		buf[i] = shortAlphabet[ms&31|uint(b&32)]
		ms >>= 5
	}
	id := buf[:]
	for ; count > 0; count >>= 6 {
		id = append(id, shortAlphabet[count&63])
	}
	return string(id)
}
