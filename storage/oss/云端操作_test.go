package oss

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/storagetest"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/storage"
)

// Test阿里云OSS储存器 在回环服务验证 SDK 请求、对象内容及前缀处理。
func Test阿里云OSS储存器(t *testing.T) {
	disk, closeServer := newLocalOSS()
	defer closeServer()
	testcheck.NoError(t, storagetest.Check(disk))
	testcheck.Checkf(t, disk.配置.PathPrefix == "docs/", "未补全路径前缀")
	if ok, err := disk.Exists("missing"); ok || err != nil {
		t.Errorf("缺失时存在 %t，错误 %v", ok, err)
	}
}

// Test公开配置 检查可通过公开配置构造客户端，空前缀不会多出斜线。
func Test公开配置(t *testing.T) {
	var backend storage.E文件储存接口 = New阿里云OSS储存器(E配置{Bucket: "demo-bucket", Endpoint: "http://127.0.0.1", AccessKeyID: "sample", AccessKeySecret: "local-example"})
	testcheck.Requiref(t, backend.(*E阿里云OSS储存器).配置.PathPrefix == "", "空前缀发生变化")
}

// Test复制对象键 区分复制源参数里空格和字面加号，避免两个有效的对象指向同一份小票。
func Test复制对象键(t *testing.T) {
	disk, stop := newLocalOSS()
	defer stop()
	for _, key := range []string{"价 目", "价+目", "价%20目"} {
		testcheck.NoError(t, disk.Put(key, key))
	}
	for _, key := range []string{"价 目", "价+目", "价%20目"} {
		to := "审核/" + key
		ok, err := disk.Copy(key, to)
		if !ok || err != nil {
			t.Fatal(key, err)
		}
		body, err := disk.Get(to)
		testcheck.Requiref(t, err == nil && string(body) == key, "对象 %q 得到 %q，错误 %v", key, body, err)
	}
}
