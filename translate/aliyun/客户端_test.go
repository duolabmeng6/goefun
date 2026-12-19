package aliyun

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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

// Test阿里云响应属性 用本地服务核对 SDK 提交的原文和翻译方向，检查 HTTP 错误、业务失败和译文缺失。
func Test阿里云响应属性(t *testing.T) {
	for _, key := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(key, "")
	}
	const source = "甲 + %20 & \"乙\"\n🌱"
	svc := New阿里云翻译("local", "sample")
	for _, tc := range []struct {
		status     int
		body, want string
		ok         bool
	}{
		{200, `{"Code":200,"Data":{"Translated":"你好"}}`, "你好", true},
		{200, `{"Code":200,"Data":{"Translated":""}}`, "", true},
		{200, `{"Code":403,"Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":200,"Data":{}}`, "", false},
		{200, `{}`, "", false},
		{400, `{"Code":"InvalidParameter","Message":"example"}`, "", false},
		{503, `{"Code":"Unavailable","Message":"example"}`, "", false},
	} {
		var called atomic.Bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called.Store(true)
			if got := r.FormValue("SourceText"); got != source {
				t.Error("SDK 提交的原文不一致")
			}
			if from, to := r.FormValue("SourceLanguage"), r.FormValue("TargetLanguage"); from != "en" || to != "zh" {
				t.Errorf("SDK 提交的源语言为 %q，目标语言为 %q，期望 en 和 zh", from, to)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		}))
		c, err := createClient(&svc.AppID, &svc.Key)
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		endpoint, protocol := strings.TrimPrefix(server.URL, "http://"), "HTTP"
		c.Endpoint, c.Protocol = &endpoint, &protocol
		got, err := svc.translateGeneral(c, source, "en_US", "zh_CN")
		server.Close()
		if !called.Load() {
			t.Errorf("状态 %d 样本 %s 未收到 SDK 请求", tc.status, tc.body)
		}
		if got != tc.want || (err == nil) != tc.ok {
			t.Errorf("状态 %d 样本 %s，得到 %q，错误存在 %t", tc.status, tc.body, got, err != nil)
		}
	}
}
