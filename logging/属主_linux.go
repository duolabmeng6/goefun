package logging

import (
	"os"
	"syscall"
)

// copyOwner 让日志轮换后仍由原用户和组持有文件。
func copyOwner(file *os.File, info os.FileInfo) error {
	stat := info.Sys().(*syscall.Stat_t)
	return file.Chown(int(stat.Uid), int(stat.Gid))
}
