//go:build !linux

package logging

import "os"

// copyOwner 非 Linux 平台沿用系统创建文件时分配的属主。
func copyOwner(*os.File, os.FileInfo) error { return nil }
