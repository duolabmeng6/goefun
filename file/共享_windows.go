//go:build windows

package file

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	lockFileEx   = kernel32.NewProc("LockFileEx")
	unlockFileEx = kernel32.NewProc("UnlockFileEx")
)

// 本机打开 通过 Windows 的文件共享位拒绝不兼容的打开请求。
func 本机打开(名称 string, 标志 int, 权限 os.FileMode, 共享 int) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(名称)
	if err != nil {
		return nil, err
	}
	access := uint32(syscall.GENERIC_READ)
	if 标志&os.O_WRONLY != 0 {
		access = syscall.GENERIC_WRITE
	}
	if 标志&os.O_RDWR != 0 {
		access = syscall.GENERIC_READ | syscall.GENERIC_WRITE
	}
	share := uint32(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE)
	if (共享-1)&E读入 != 0 {
		share &^= syscall.FILE_SHARE_READ
	}
	if (共享-1)&E写出 != 0 {
		share &^= syscall.FILE_SHARE_WRITE
	}
	creation := uint32(syscall.OPEN_EXISTING)
	if 标志&os.O_CREATE != 0 {
		creation = syscall.OPEN_ALWAYS
	}
	fd, err := syscall.CreateFile(name, access, share, nil, creation, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), 名称), nil
}

// 登记共享 在 Windows 上由 CreateFile 完成共享检查。
func (h *打开项) 登记共享(清空 bool) bool { return true }

// 外部可访问末尾 保留请求范围。系统在执行读写时检查外部锁。
func (h *打开项) 外部可访问末尾(首, 尾 int) int { return 尾 }

// 操作区域锁 使用非阻塞排他区域锁，只有锁冲突才交由上层重试。
func (h *打开项) 操作区域锁(r 区间, 加锁 bool) (bool, bool) {
	if h.磁盘 == nil {
		return true, false
	}
	off := syscall.Overlapped{Offset: uint32(r.首), OffsetHigh: uint32(uint64(r.首) >> 32)}
	n := uint64(r.尾 - r.首)
	lo, hi := uintptr(uint32(n)), uintptr(n>>32)
	if 加锁 {
		const exclusiveNoWait = 3
		ok, _, err := lockFileEx.Call(h.磁盘.Fd(), exclusiveNoWait, 0, lo, hi, uintptr(unsafe.Pointer(&off)))
		return ok != 0, err == syscall.Errno(33)
	}
	ok, _, _ := unlockFileEx.Call(h.磁盘.Fd(), 0, lo, hi, uintptr(unsafe.Pointer(&off)))
	return ok != 0, false
}
