package aliyun

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

const sampleText = "甲 + %20 & \"乙\"\n🌱"

// Test阿里云签名 使用旧版客户端为固定时间、随机串和合成凭据求出的 RPC 签名，核对正文的转义规则。
func Test阿里云签名(t *testing.T) {
	svc := New阿里云翻译("local", "example&secret+")
	req, err := svc.request(sampleText, "en_US", "zh_CN", "2026-01-02T03:04:05Z", "0123456789abcdef0123456789abcdef")
	testcheck.NoError(t, err)
	defer req.Body.Close()
	query := req.URL.Query()
	if req.Method != "POST" || req.URL.Scheme != "https" || req.URL.Host != "mt.cn-hangzhou.aliyuncs.com" || req.URL.Path != "/" || query.Get("Signature") != "ZwU9H70nHixB8DV64WdguinarO4=" {
		t.Fatal("翻译端点或 RPC 签名有误")
	}
	if req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || req.Header.Get("X-Acs-Version") != "2018-10-12" || req.Header.Get("X-Acs-Action") != "TranslateGeneral" {
		t.Fatal("翻译请求头不符")
	}
	if len(query) != 9 || req.PostFormValue("SourceText") != sampleText || req.PostFormValue("Scene") != "general" || req.PostFormValue("FormatType") != "text" || len(req.PostForm) != 5 {
		t.Fatal("表单内容或参数位置错误")
	}
}

type localTransport struct {
	addr string
	http.RoundTripper
}

// RoundTrip 只把完整的公开翻译请求转交给回环服务。
func (tr localTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	local := r.Clone(r.Context())
	local.URL.Scheme, local.URL.Host, local.Host = "http", tr.addr, tr.addr
	return tr.RoundTripper.RoundTrip(local)
}

// Test阿里云响应属性 用本地服务核对提交的原文和翻译方向，区分服务错误、缺失字段和空译文。
func Test阿里云响应属性(t *testing.T) {
	svc := New阿里云翻译("local", "sample")
	original := rpcClient
	t.Cleanup(func() { rpcClient = original })
	for _, tc := range []struct {
		status     int
		body, want string
		ok         bool
	}{
		{200, `{"Code":200,"Data":{"Translated":"你好"}}`, "你好", true},
		{200, `{"Code":200,"Data":{"Translated":""}}`, "", true},
		{200, `{"Code":"200","Data":{"Translated":"一\n二"}}`, "一\n二", true},
		{200, `{"Code":"200.9","Data":{"Translated":12.300}}`, "12.300", true},
		{200, `{"Data":{"Translated":true}}`, "true", true},
		{200, `{"Code":2.0e2,"Data":{"Translated":"你好"}}`, "你好", true},
		{200, `{"Code":200.0e2,"Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":false,"Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":true,"Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":"bad","Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":403,"Data":{"Translated":"拒绝"}}`, "", false},
		{200, `{"Code":200,"Data":{}}`, "", false},
		{200, `{"Data":{"Translated":null}}`, "", false},
		{200, `{"Data":{"Translated":[]}}`, "", false},
		{200, `{"Data":{"translated":"字段大小写不符"}}`, "", false},
		{200, `{}`, "", false},
		{200, `{`, "", false},
		{400, `{"Code":"InvalidParameter","Message":"example"}`, "", false},
		{503, `{"Code":"Unavailable","Message":"example"}`, "", false},
	} {
		var called atomic.Bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called.Store(true)
			if got := r.FormValue("SourceText"); got != sampleText {
				t.Error("提交的原文不一致")
			}
			if from, to := r.FormValue("SourceLanguage"), r.FormValue("TargetLanguage"); from != "en" || to != "zh" {
				t.Errorf("提交的源语言为 %q，目标语言为 %q，期望 en 和 zh", from, to)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		}))
		client := *original
		client.Transport = localTransport{server.Listener.Addr().String(), original.Transport}
		client.Timeout = 5 * time.Second
		rpcClient = &client
		got, err := svc.E翻译(sampleText, "en_US", "zh_CN")
		server.Close()
		if !called.Load() || got != tc.want || (err == nil) != tc.ok {
			t.Errorf("状态 %d 样本 %s，得到 %q，错误存在 %t", tc.status, tc.body, got, err != nil)
		}
	}
}

// Test阿里云请求限制 验证拒绝重定向，错误中不应出现签名、凭据或原始响应内容。
func Test阿里云请求限制(t *testing.T) {
	svc := New阿里云翻译("local-id", "example+key")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/move":
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
		case "/bad":
			w.Header().Set("Location", "/%?k=example%2Bkey&v=sample")
			w.WriteHeader(307)
		case "/deny":
			w.WriteHeader(403)
			io.WriteString(w, `{"code":"Denied","message":"拒绝 example%2Bkey sample local-id 原始内容","requestId":"example","Extra":"不应回显"}`)
		default:
			t.Error("不应跟随重定向")
		}
	}))
	defer server.Close()
	for _, path := range []string{"/move", "/bad", "/deny"} {
		req, err := http.NewRequest("POST", server.URL+path+"?Signature=sample", nil)
		testcheck.NoError(t, err)
		got, err := svc.translateGeneral(req, "原始内容")
		if got != "" || err == nil || strings.Contains(err.Error(), "Signature") || strings.Contains(err.Error(), "不应回显") {
			t.Fatalf("未拒绝或泄露参数 %s", path)
		}
		for _, s := range []string{"example%2Bkey", "sample", "local-id", "原始内容"} {
			testcheck.Requiref(t, !strings.Contains(err.Error(), s), "回显了凭据、签名或原文")
		}
		if path == "/deny" {
			for _, field := range []string{"403", "Denied", "拒绝", "example"} {
				if !strings.Contains(err.Error(), field) {
					t.Fatalf("服务错误缺少 %s", field)
				}
			}
		}
	}
	req, err := http.NewRequest("POST", "invalid://example.invalid/?Signature=sample", nil)
	testcheck.NoError(t, err)
	_, err = svc.translateGeneral(req, "")
	var urlErr *url.Error
	if err == nil || errors.As(err, &urlErr) || strings.Contains(err.Error(), "Signature") {
		t.Fatal("错误中包含签名地址")
	}
}
