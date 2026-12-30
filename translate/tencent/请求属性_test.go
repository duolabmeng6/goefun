package tencent

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

type localTransport func(*http.Request) (*http.Response, error)

// RoundTrip 只调用内存中的本地应答，测试期间不发网络请求。
func (f localTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	return f(req)
}

// Test腾讯请求签名 使用旧版 SDK v1.0.679 配合本地占位凭据生成的固定请求，核对 UTC 日期和正文转义。
func Test腾讯请求签名(t *testing.T) {
	const input = "甲\n\"中文\" & 乙🌱"
	const body = `{"SourceText":"甲\n\"中文\" \u0026 乙🌱","Source":"en","Target":"zh","ProjectId":0}`
	const auth = "TC3-HMAC-SHA256 Credential=local/2026-12-20/tmt/tc3_request, SignedHeaders=content-type;host, Signature=373cd4028c8f3d2e3964abb7f965dbb81cb5f74b149897b5fdad13b0d395137e"
	now := time.Unix(1797751380, 0).In(time.FixedZone("本地", -8*3600))
	req, err := New腾讯翻译("local", "sample").request(input, "en_US", "zh_CN", now)
	testcheck.NoError(t, err)
	defer req.Body.Close()
	data, err := io.ReadAll(req.Body)
	if err != nil || string(data) != body || req.Method != "POST" || req.URL.String() != "https://tmt.tencentcloudapi.com/" {
		t.Fatal("腾讯请求地址或正文错误", err)
	}
	for key, want := range map[string]string{
		"Content-Type": "application/json", "X-TC-Action": "TextTranslate", "X-TC-Version": "2018-03-21",
		"X-TC-Region": "ap-beijing", "X-TC-Language": "zh-CN", "X-TC-Timestamp": "1797751380", "Authorization": auth,
	} {
		if req.Header.Get(key) != want {
			t.Errorf("请求头 %s 与固定样本不符", key)
		}
	}
}

// Test腾讯响应属性 验证译文缺失、空串、服务端错误、传输故障和拒绝重定向的行为。
func Test腾讯响应属性(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	const success = `{"Response":{"TargetText":"甲乙","RequestId":"local"}}`
	const missing = "腾讯翻译响应缺少译文"
	for _, tc := range []struct {
		status            int
		reply, want, code string
	}{
		{200, success, "甲乙", ""},
		{200, `{"Response":{"TargetText":"","RequestId":"local"}}`, "", ""},
		{200, `{"Response":{"RequestId":"local"}}`, "", missing},
		{200, `{"Response":{"TargetText":null,"RequestId":"local"}}`, "", missing},
		{200, `{"Response":{"Error":{"Code":"InvalidParameter","Message":"sample"},"RequestId":"local"}}`, "", "InvalidParameter"},
		{403, `{"Response":{"Error":{"Code":"Denied"}}}`, "", "Denied"},
		{200, `{"code":1,"codeDesc":"OldAPI","message":"test"}`, "", "OldAPI"},
		{200, `{"Response":{"TargetText":1}}`, "", "ClientError.ParseJsonError"},
		{200, `{"code":"bad"}`, "", "ClientError.ParseJsonError"},
		{200, "{", "", "ClientError.ParseJsonError"},
		{307, success, "", "ClientError.HttpStatusCodeError"},
		{0, "", "", "ClientError.NetworkError"},
	} {
		calls := 0
		http.DefaultTransport = localTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if _, ok := req.Context().Deadline(); !ok {
				t.Fatal("请求未设置超时")
			}
			if tc.status == 0 {
				return nil, errors.New("本地模拟失败")
			}
			h := make(http.Header)
			if tc.status == 307 {
				h.Set("Location", "https://example.invalid/")
			}
			return &http.Response{StatusCode: tc.status, Header: h, Body: io.NopCloser(strings.NewReader(tc.reply))}, nil
		})
		got, err := New腾讯翻译("local", "sample").E翻译("hello", "en_US", "zh_CN")
		if calls != 1 || got != tc.want || (err == nil) != (tc.code == "") {
			t.Fatalf("状态 %d，响应 %q，调用 %d 次，译文 %q，错误 %v", tc.status, tc.reply, calls, got, err)
		}
		if err == nil {
			continue
		}
		if tc.code == missing {
			if err.Error() != missing {
				t.Error(err)
			}
			continue
		}
		var e interface {
			GetCode() string
			GetMessage() string
			GetRequestId() string
		}
		if !errors.As(err, &e) || e.GetCode() != tc.code {
			t.Fatalf("错误码应为 %q，实际为 %v", tc.code, err)
		}
		if tc.code == "InvalidParameter" && (e.GetMessage() != "sample" || e.GetRequestId() != "local" || err.Error() != "[TencentCloudSDKError] Code=InvalidParameter, Message=sample, RequestId=local") {
			t.Error(err)
		}
		if tc.code == "OldAPI" && err.Error() != "[TencentCloudSDKError] Code=OldAPI, Message=test" {
			t.Error(err)
		}
	}
}

// Test腾讯响应压缩 兼容未由 HTTP 传输层解压的应答，拒绝损坏数据与未知编码。
func Test腾讯响应压缩(t *testing.T) {
	const text = `{"Response":{"TargetText":"翻译"}}`
	for _, encoding := range []string{"gzip", "deflate", "broken", "other"} {
		var buf bytes.Buffer
		var writer io.WriteCloser
		switch encoding {
		case "gzip":
			writer = gzip.NewWriter(&buf)
		case "deflate":
			writer, _ = flate.NewWriter(&buf, flate.DefaultCompression)
		}
		if writer != nil {
			if _, err := io.WriteString(writer, text); err != nil {
				t.Fatal(err)
			}
			testcheck.NoError(t, writer.Close())
		}
		if encoding == "broken" {
			encoding = "gzip"
		}
		resp := &http.Response{Header: http.Header{"Content-Encoding": {encoding}}, Body: io.NopCloser(&buf)}
		got, err := responseBody(resp)
		if writer != nil && (err != nil || string(got) != text) || writer == nil && err == nil {
			t.Errorf("编码 %s，内容 %q，错误 %v", encoding, got, err)
		}
	}
}
