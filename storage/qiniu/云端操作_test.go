package qiniu

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/storagetest"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/storage"
)

// Test七牛KODO储存器 在回环服务验证 SDK 请求、对象内容及前缀处理。
func Test七牛KODO储存器(t *testing.T) {
	disk, closeServer := newLocalKODO()
	defer closeServer()
	testcheck.NoError(t, storagetest.Check(disk))
	if data, err := disk.Get("missing"); err == nil || data != nil {
		t.Fatal("错误响应不应作为文件返回")
	}
	testcheck.Checkf(t, disk.配置.PathPrefix == "docs/", "未补全路径前缀")
	disk.配置.Private = true
	if data, err := disk.Get("a.txt"); err != nil || len(data) != 512 {
		t.Fatalf("私有空间下载长度 %d，错误 %v", len(data), err)
	}
	if ok, err := disk.Exists("missing"); ok || err == nil {
		t.Error("未找到时应返回 SDK 错误")
	}
}

// Test公开配置 检查可通过公开配置构造客户端，空前缀不会多出斜线。
func Test公开配置(t *testing.T) {
	var backend storage.E文件储存接口 = New七牛KODO储存器(E配置{Bucket: "demo-bucket", Domain: "http://127.0.0.1", AccessKeyID: "sample", AccessKeySecret: "local-example"})
	testcheck.Requiref(t, backend.(*E七牛KODO储存器).配置.PathPrefix == "", "空前缀发生变化")
}

// Test对象键往返 使用不同内容区分空格、加号和字面百分号，在私有与公开下载中都应按原键读取。
func Test对象键往返(t *testing.T) {
	disk, stop := newLocalKODO()
	defer stop()
	keys := []string{"书店", "书店?号", "书店#号", "价 目", "价+目", "价%20目", "折扣50%", "预订📚", "报价&库存", "子目录/一|二"}
	for _, key := range keys {
		testcheck.NoError(t, disk.Put(key, key))
	}
	for _, private := range []bool{false, true} {
		disk.配置.Private = private
		for _, key := range keys {
			b, err := disk.Get(key)
			testcheck.Requiref(t, err == nil && string(b) == key, "私有=%t，对象 %q 得到 %q，错误 %v", private, key, b, err)
		}
	}
	for _, domain := range []string{"", "http://%", "https://[::1", "http://127.0.0.1/path?query", "http://127.0.0.1/#frag"} {
		disk := New七牛KODO储存器(E配置{Domain: domain})
		if data, e := disk.Get("书店"); e == nil || data != nil {
			t.Errorf("接受了无效下载域名 %q", domain)
		}
	}
}
