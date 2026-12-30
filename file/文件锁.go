package file

import (
	"math"
	"time"
)

// 可访问末尾 找到半开区间内最早的他人锁，锁的持有者仍可读写。
func (h *打开项) 可访问末尾(首, 尾 int) int {
	if h.磁盘 == nil {
		return 尾
	}
	return h.外部可访问末尾(首, h.本地可访问末尾(首, 尾))
}

// 本地可访问末尾 检查进程内文件号。加锁请求另由系统原子执行并报告能否重试。
func (h *打开项) 本地可访问末尾(首, 尾 int) int {
	if len(h.组.成员) == 1 && h.组.成员[h] {
		return 尾
	}
	for other := range h.组.成员 {
		if other == h {
			continue
		}
		for _, r := range other.锁 {
			if r.首 < 尾 && 首 < r.尾 {
				if r.首 <= 首 {
					return 首
				}
				尾 = r.首
			}
		}
	}
	return 尾
}

// E锁住文件 排他锁住从位置开始的若干字节，成功返回 true。位置从 0 开始。
//
// 本包中同一文件的其他文件号不能读写已锁区域。重复锁定会失败。
// Windows 使用系统区域锁，Linux 使用建议锁，其他平台只协调当前进程内的文件号。
// 重试毫秒数默认 0，传 -1 表示一直重试到成功或文件关闭。关闭文件时释放其锁。
// 请用相同的文件号、位置和长度调用 [E解锁文件]。
func E锁住文件(文件号, 位置, 长度 int, 重试毫秒 ...int) bool {
	if 位置 < 0 || 长度 <= 0 || 长度 > math.MaxInt-位置 || len(重试毫秒) > 1 {
		return false
	}
	wait := 0
	if len(重试毫秒) > 0 {
		wait = 重试毫秒[0]
	}
	if wait < -1 || int64(wait) > math.MaxInt64/int64(time.Millisecond) {
		return false
	}
	r := 区间{位置, 位置 + 长度}
	until := time.Now().Add(time.Duration(wait) * time.Millisecond)
	for {
		h := 取得(文件号)
		if h == nil {
			return false
		}
		for _, own := range h.锁 {
			if own.首 < r.尾 && r.首 < own.尾 {
				h.组.Unlock()
				return false
			}
		}
		if h.本地可访问末尾(r.首, r.尾) == r.尾 {
			ok, retry := h.操作区域锁(r, true)
			if ok {
				h.锁 = append(h.锁, r)
			}
			if ok || !retry {
				h.组.Unlock()
				return ok
			}
		}
		h.组.Unlock()
		delay := 5 * time.Millisecond
		if wait >= 0 {
			left := time.Until(until)
			if left <= 0 {
				return false
			}
			if left < delay {
				delay = left
			}
		}
		time.Sleep(delay)
	}
}

// E解锁文件 解除与加锁参数完全一致的区域锁。文件号无效或范围不同返回 false。
func E解锁文件(文件号, 位置, 长度 int) bool {
	h := 取得(文件号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	for i, r := range h.锁 {
		if r.首 == 位置 && r.尾-r.首 == 长度 {
			if ok, _ := h.操作区域锁(r, false); !ok {
				return false
			}
			h.锁 = append(h.锁[:i], h.锁[i+1:]...)
			return true
		}
	}
	return false
}
