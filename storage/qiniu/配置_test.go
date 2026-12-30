package qiniu_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/qiniu"
)

// Test包外注册 验证外部调用方可以配置下载域名并注册七牛，不向服务器发送请求。
func Test包外注册(t *testing.T) {
	cfg := qiniu.E配置{Domain: "http://127.0.0.1", Bucket: "demo-bucket", Private: true}
	disk := storage.New文件储存类("qiniu")
	testcheck.Requiref(t, disk.E设置储存器("qiniu", qiniu.New七牛KODO储存器(cfg)) == disk, "注册后实例发生变化")
}
