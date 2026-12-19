//go:build linux

package file

import (
	"math"
	"os"
	"runtime"
	"syscall"
)

// Linux 3.15 起支持按打开文件描述的记录锁。不同文件号独立持锁，关闭其他
// 文件号不会误释放已有的锁。命令号来自 Linux UAPI 的 asm-generic/fcntl.h。
const (
	查询描述锁 = 36 // F_OFD_GETLK
	设置描述锁 = 37 // F_OFD_SETLK
	共享槽数  = 1024
	共享起始  = math.MaxInt64 - 4*共享槽数
)

// 本机打开 在登记共享限制之前打开磁盘文件，不使用截断标志。
func 本机打开(名称 string, 标志 int, 权限 os.FileMode, 共享 int) (*os.File, error) {
	return os.OpenFile(名称, 标志, 权限)
}

// 磁盘长度 直接查询文件描述符，避免每次读取都分配 FileInfo。调用方持有文件组锁，防止并发关闭。
func 磁盘长度(f *os.File) (int64, error) {
	fd := int(f.Fd())
	var stat syscall.Stat_t
	for {
		err := syscall.Fstat(fd, &stat)
		if err != syscall.EINTR {
			runtime.KeepAlive(f)
			return stat.Size, err
		}
	}
}

// 查询锁 检查其他文件描述持有的首个冲突锁。查询自身已持有的锁不会冲突。
func (h *打开项) 查询锁(start, length int64) (syscall.Flock_t, error) {
	lk := syscall.Flock_t{Type: syscall.F_WRLCK, Start: start, Len: length}
	err := syscall.FcntlFlock(h.磁盘.Fd(), 查询描述锁, &lk)
	return lk, err
}

// 设置锁 只尝试一次。E锁住文件 负责重试及超时处理。
func (h *打开项) 设置锁(start, length int64, kind int16) error {
	lk := syscall.Flock_t{Type: kind, Start: start, Len: length}
	return syscall.FcntlFlock(h.磁盘.Fd(), 设置描述锁, &lk)
}

// 登记共享 在可用文件尺寸以外用四组建议锁标记读、写、禁止读、禁止写。
// 先声明自身标志再检查冲突，登记失败由调用者关闭描述符，一并释放已设的锁。
// 只写描述符不能设置读锁，所以在同一组内选择不同的写锁位置。
func (h *打开项) 登记共享(清空 bool) bool {
	if _, err := h.查询锁(共享起始, 1); err != nil {
		return h.禁止 == 0 && (err == syscall.EINVAL || err == syscall.ENOSYS || err == syscall.EOPNOTSUPP)
	}
	h.本机锁 = true
	flags := h.权限 | h.禁止<<2
	for i := 0; i < 4; i++ {
		if flags&(1<<i) == 0 {
			continue
		}
		start := int64(共享起始) + int64(i)*共享槽数
		if h.权限 != E写出 {
			if err := h.设置锁(start, 1, syscall.F_RDLCK); err != nil {
				return false
			}
			continue
		}
		for j := int64(1); ; j++ {
			if j >= 共享槽数 {
				return false
			}
			err := h.设置锁(start+j, 1, syscall.F_WRLCK)
			if err == nil {
				break
			}
			if err != syscall.EAGAIN && err != syscall.EACCES {
				return false
			}
		}
	}
	for i := 0; i < 4; i++ {
		if flags&(1<<(i^2)) == 0 {
			continue
		}
		lk, err := h.查询锁(int64(共享起始)+int64(i)*共享槽数, 共享槽数)
		if err != nil || lk.Type != syscall.F_UNLCK {
			return false
		}
	}
	if 清空 {
		lk, err := h.查询锁(0, 共享起始)
		if err != nil || lk.Type != syscall.F_UNLCK {
			return false
		}
	}
	return true
}

// 外部可访问末尾 将操作范围限制到其他进程第一个锁之前，查询异常时拒绝访问。
func (h *打开项) 外部可访问末尾(首, 尾 int) int {
	if !h.本机锁 || 首 >= 尾 {
		return 尾
	}
	if int64(尾) > 共享起始 {
		return 首
	}
	for 首 < 尾 {
		lk, err := h.查询锁(int64(首), int64(尾-首))
		if err != nil {
			return 首
		}
		if lk.Type == syscall.F_UNLCK || lk.Start >= int64(尾) {
			break
		}
		if lk.Start <= int64(首) {
			return 首
		}
		尾 = int(lk.Start)
	}
	return 尾
}

// 操作区域锁 返回是否成功和冲突是否允许重试。只读文件用共享读锁并再次排除其他读锁。
func (h *打开项) 操作区域锁(r 区间, 加锁 bool) (bool, bool) {
	if h.磁盘 == nil {
		return true, false
	}
	if !h.本机锁 || int64(r.尾) > 共享起始 {
		return false, false
	}
	kind := int16(syscall.F_UNLCK)
	if 加锁 {
		kind = syscall.F_WRLCK
		if h.权限 == E读入 {
			kind = syscall.F_RDLCK
		}
	}
	start, length := int64(r.首), int64(r.尾-r.首)
	if err := h.设置锁(start, length, kind); err != nil {
		return false, err == syscall.EAGAIN || err == syscall.EACCES
	}
	if kind == syscall.F_RDLCK && h.外部可访问末尾(r.首, r.尾) != r.尾 {
		if err := h.设置锁(start, length, syscall.F_UNLCK); err != nil {
			return false, false
		}
		return false, true
	}
	return true, false
}
