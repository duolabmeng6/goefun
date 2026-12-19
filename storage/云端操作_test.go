package storage

import (
	"testing"
)

// Test七牛KODO储存器 在回环服务验证 SDK 请求、对象内容及前缀处理。
func Test七牛KODO储存器(t *testing.T) {
	disk, closeServer := newLocalKODO()
	defer closeServer()
	checkDisk(t, disk)
	if disk.七牛KODO储存器配置.PathPrefix != "docs/" {
		t.Error("未补全路径前缀")
	}
	disk.七牛KODO储存器配置.Private = true
	if data, err := disk.Get("a.txt"); err != nil || len(data) != 512 {
		t.Fatalf("私有空间下载长度 %d，错误 %v", len(data), err)
	}
	if ok, err := disk.Exists("missing"); ok || err == nil {
		t.Error("未找到时应返回 SDK 错误")
	}
}

// Test阿里云OSS储存器 在回环服务验证 SDK 请求、对象内容及前缀处理。
func Test阿里云OSS储存器(t *testing.T) {
	disk, closeServer := newLocalOSS()
	defer closeServer()
	checkDisk(t, disk)
	if disk.阿里云OSS储存器配置.PathPrefix != "docs/" {
		t.Error("未补全路径前缀")
	}
	if ok, err := disk.Exists("missing"); ok || err != nil {
		t.Errorf("缺失时存在 %t，错误 %v", ok, err)
	}
}
