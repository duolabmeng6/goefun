package oss_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/oss"
)

// Test包外注册 验证外部调用方可以配置并注册 OSS，不向服务器发送请求。
func Test包外注册(t *testing.T) {
	cfg := oss.E配置{Endpoint: "http://127.0.0.1", Bucket: "demo-bucket"}
	disk := storage.New文件储存类("oss")
	testcheck.Requiref(t, disk.E设置储存器("oss", oss.New阿里云OSS储存器(cfg)) == disk, "注册后实例发生变化")
}
