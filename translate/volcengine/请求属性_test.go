package volcengine

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

type 本机传输 func(*http.Request) (*http.Response, error)

// RoundTrip 直接返回当前用例的响应，不连接外部服务。
func (f 本机传输) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Test火山请求属性 核对翻译方向、特殊字符的往返以及状态、字段缺失与空译文的区别。
func Test火山请求属性(t *testing.T) {
	const from, to = "en\"", "zh\\"
	svc := New火山翻译("local", "sample")
	svc.E语言转转换键值["English"] = from
	svc.E语言转转换键值["Simplified Chinese"] = to
	for _, tc := range []struct {
		status     int
		body, want string
		ok         bool
	}{
		{200, `{"TranslationList":[{"Translation":"译文"}]}`, "译文", true},
		{200, `{"TranslationList":[{"Translation":""}]}`, "", true},
		{200, `{"TranslationList":[]}`, "", false},
		{200, `{"TranslationList":[{}]}`, "", false},
		{200, `{"TranslationList":[{"Translation":null}]}`, "", false},
		{200, `{"ResponseMetadata":{"Error":{"Code":"例子"}},"TranslationList":[{"Translation":"异常"}]}`, "", false},
		{200, `{`, "", false},
		{403, `{"TranslationList":[{"Translation":"拒绝"}]}`, "", false},
		{503, "服务不可用", "", false},
	} {
		for _, input := range []string{"hello", "hi \"中文\"\n", "\\\x00🌱\t"} {
			called := false
			client := &http.Client{Transport: 本机传输(func(r *http.Request) (*http.Response, error) {
				testcheck.Checkf(t, !called, "不应重试翻译请求")
				called = true
				if _, ok := r.Context().Deadline(); !ok {
					t.Error("翻译请求缺少超时限制")
				}
				defer r.Body.Close()
				var msg struct {
					SourceLanguage, TargetLanguage string
					TextList                       []string
				}
				err := json.NewDecoder(r.Body).Decode(&msg)
				if err != nil || r.URL.Scheme != "https" || r.URL.Host != "open.volcengineapi.com" || msg.SourceLanguage != from || msg.TargetLanguage != to || len(msg.TextList) != 1 || msg.TextList[0] != input {
					t.Error("火山翻译请求协议或正文错误")
				}
				return &http.Response{StatusCode: tc.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			got, err := svc.translateText(client, input, "en_US", "zh_CN")
			if !called || got != tc.want || (err == nil) != tc.ok {
				t.Fatalf("状态 %d 样本 %s，得到 %q，错误存在 %t", tc.status, tc.body, got, err != nil)
			}
		}
	}
}

// Test火山固定签名 按原客户端在闰日生成的样本核对 UTC 时间、查询顺序、正文摘要和完整请求签名。
func Test火山固定签名(t *testing.T) {
	svc := New火山翻译("local", "sample")
	body := []byte(`{"SourceLanguage":"en","TargetLanguage":"zh","TextList":["hi \"中文\"\n"]}`)
	now := time.Date(2024, 2, 29, 17, 8, 7, 0, time.FixedZone("UTC+8", 8*3600))
	req, err := svc.signedRequest(body, now)
	if err != nil {
		t.Fatal(err)
	}
	defer req.Body.Close()
	if req.Method != "POST" || req.URL.String() != "https://open.volcengineapi.com/?Action=TranslateText&Version=2020-06-01" {
		t.Fatalf("请求方法或地址不符 %s %s", req.Method, req.URL)
	}
	for name, want := range map[string]string{
		"Content-Type":     "application/json",
		"Accept":           "application/json",
		"X-Date":           "20240229T090807Z",
		"X-Content-Sha256": "2ad7cd87bfcabd6fcb4b9feaa9e4d6708b3bce9232e1fbbf2f24d396da223ca7",
		"Authorization":    "HMAC-SHA256 Credential=local/20240229/cn-north-1/translate/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=bb34ca75b9ab37325f040eb9b7116319e0dad126ca3a302fd645a9b302e47887",
	} {
		if req.Header.Get(name) != want {
			t.Errorf("请求头 %s 与样本不符", name)
		}
	}
}

// Test火山代理选择 验证代理地址、域名边界、通配符和端口规则，避免把凭据发往错误的代理。
func Test火山代理选择(t *testing.T) {
	for _, tc := range []struct{ proxy, skip, want string }{
		{"", "", ""},
		{"localhost:8080", "", "http://localhost:8080"},
		{"http://localhost", "*", ""},
		{"http://localhost", "example.org, VOLCENGINEAPI.COM:443", ""},
		{"http://localhost", "*.volcengineapi.com", ""},
		{"http://localhost", "open.volcengineapi.com", ""},
		{"http://localhost", ".volcengineapi.com", ""},
		{"http://localhost", ".open.volcengineapi.com", "http://localhost"},
		{"http://localhost", "*.open.volcengineapi.com", "http://localhost"},
		{"socks5://localhost", "volcengineapi.com:80", "socks5://localhost"},
		{"https://localhost", "engineapi.com", "https://localhost"},
	} {
		proxy := translationProxy(tc.proxy, tc.skip)
		var got string
		if proxy != nil {
			got = proxy.String()
		}
		if got != tc.want {
			t.Errorf("排除项 %q 得到 %q，期望 %q", tc.skip, got, tc.want)
		}
	}
}

// Test火山重定向 确认带签名的请求只发往原站，跳转按原站状态和正文报告失败。
func Test火山重定向(t *testing.T) {
	svc := New火山翻译("local", "sample")
	client := *translationClient
	client.Transport = 本机传输(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		testcheck.Requiref(t, r.URL.Host == "open.volcengineapi.com", "请求被转发至另一地址")
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://other.invalid/"}}, Body: io.NopCloser(strings.NewReader("跳转"))}, nil
	})
	got, err := svc.translateText(&client, "示例", "zh_CN", "en_US")
	if got != "" || err == nil || err.Error() != "api TranslateText http code 302 body 跳转" {
		t.Fatalf("重定向得 %q 和 %v", got, err)
	}
}
