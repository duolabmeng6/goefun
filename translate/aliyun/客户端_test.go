package aliyun

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	alimt "github.com/alibabacloud-go/alimt-20181012/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

// TestCreateClient 阿里云 SDK 可用示例配置在本地构造客户端，不请求翻译服务。
func TestCreateClient(t *testing.T) {
	id, secret := "local", "sample"
	c, err := createClient(&id, &secret)
	if err != nil || c == nil || c.Endpoint == nil || *c.Endpoint == "" {
		t.Errorf("初始化客户端失败 %v", err)
	}
}

// Test阿里云响应属性 用本地服务驱动实际 SDK，检查 HTTP 错误状态、业务失败和缺少译文字段时都返回错误。
func Test阿里云响应属性(t *testing.T) {
	for _, key := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(key, "")
	}
	const source = "甲 + %20 & \"乙\"\n🌱"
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
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.FormValue("SourceText"); got != source {
				t.Error("SDK 提交的原文不一致")
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		}))
		id, secret := "local", "sample"
		c, err := createClient(&id, &secret)
		if err != nil {
			server.Close()
			t.Fatal(err)
		}
		endpoint, protocol := strings.TrimPrefix(server.URL, "http://"), "HTTP"
		c.Endpoint, c.Protocol = &endpoint, &protocol
		got, err := translateGeneral(c, &alimt.TranslateGeneralRequest{
			SourceText: tea.String(source), SourceLanguage: tea.String("en"), TargetLanguage: tea.String("zh"),
			FormatType: tea.String("text"), Scene: tea.String("general"),
		})
		server.Close()
		if got != tc.want || (err == nil) != tc.ok {
			t.Errorf("状态 %d 样本 %s，得到 %q，错误存在 %t", tc.status, tc.body, got, err != nil)
		}
	}
}
