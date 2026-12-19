//go:build !linux && !windows

package file

import "os"

// 本机打开 使用平台标准文件接口，进程内共享规则由文件表检查。
func 本机打开(名称 string, 标志 int, 权限 os.FileMode, 共享 int) (*os.File, error) {
	return os.OpenFile(名称, 标志, 权限)
}

// 登记共享 在没有跨进程适配的平台上沿用进程内检查。
func (h *打开项) 登记共享(清空 bool) bool { return true }

// 外部可访问末尾 仅使用进程内区域锁确定的可访问范围。
func (h *打开项) 外部可访问末尾(首, 尾 int) int { return 尾 }

// 操作区域锁 在进程内文件表登记和删除区域锁，不额外调用系统锁。
func (h *打开项) 操作区域锁(r 区间, 加锁 bool) (bool, bool) { return true, false }
