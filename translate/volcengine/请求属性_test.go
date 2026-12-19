package volcengine

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type 本机传输 func(*http.Request) (*http.Response, error)

// RoundTrip 直接返回当前用例的响应，不连接外部服务。
func (f 本机传输) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Test火山请求属性 核对翻译方向、特殊字符的往返以及状态、字段缺失与空译文的区别。
func Test火山请求属性(t *testing.T) {
	t.Setenv("VOLC_ACCESSKEY", "sample")
	t.Setenv("VOLC_SECRETKEY", "sample")
	const from, to = "en\"", "zh\\"
	svc := New火山翻译("local", "sample")
	svc.E语言转转换键值["English"] = from
	svc.E语言转转换键值["Simplified Chinese"] = to
	client := newClient(svc.AppID, svc.Key)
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
	} {
		for _, input := range []string{"hello", "hi \"中文\"\n", "\\\x00🌱\t"} {
			called := false
			client.Client = &http.Client{Transport: 本机传输(func(r *http.Request) (*http.Response, error) {
				called = true
				defer r.Body.Close()
				var msg struct {
					SourceLanguage, TargetLanguage string
					TextList                       []string
				}
				err := json.NewDecoder(r.Body).Decode(&msg)
				if err != nil || r.URL.Scheme != "https" || r.URL.Host != "open.volcengineapi.com" || msg.SourceLanguage != from || msg.TargetLanguage != to || len(msg.TextList) != 1 || msg.TextList[0] != input {
					t.Error("SDK 请求协议或正文错误")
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
