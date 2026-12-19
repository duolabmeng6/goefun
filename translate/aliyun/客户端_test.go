package aliyun

import (
	"testing"
)

// TestCreateClient 阿里云 SDK 可用示例配置在本地构造客户端，不请求翻译服务。
func TestCreateClient(t *testing.T) {
	id, secret := "local", "sample"
	c, err := createClient(&id, &secret)
	if err != nil || c == nil || c.Endpoint == nil || *c.Endpoint == "" {
		t.Errorf("初始化客户端失败 %v", err)
	}
}
