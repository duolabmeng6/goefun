package tencent

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
)

type 腾讯应答 struct {
	t            *testing.T
	input, reply string
}

// RoundTrip 检查客户端写出的协议和原文，返回当前用例指定的响应。
func (r 腾讯应答) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	var data struct{ SourceText, Source, Target string }
	if json.NewDecoder(req.Body).Decode(&data) != nil || data.SourceText != r.input || data.Source != "en" || data.Target != "zh" || req.URL.Scheme != "https" {
		r.t.Error("协议或翻译字段错误")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(r.reply)), Header: make(http.Header)}, nil
}

// Test腾讯响应属性 通过 SDK 核对译文字段存在、缺失、为空和服务端错误的结果。
func Test腾讯响应属性(t *testing.T) {
	old := common.DefaultHttpClient
	defer func() { common.DefaultHttpClient = old }()
	const input = "甲\n\"中文\" & 乙🌱"
	for _, tc := range []struct {
		reply, want string
		ok          bool
	}{
		{`{"Response":{"TargetText":"甲乙","RequestId":"local"}}`, "甲乙", true},
		{`{"Response":{"TargetText":"","RequestId":"local"}}`, "", true},
		{`{"Response":{"RequestId":"local"}}`, "", false},
		{`{"Response":{"TargetText":null,"RequestId":"local"}}`, "", false},
		{`{"Response":{"Error":{"Code":"InvalidParameter","Message":"sample"},"RequestId":"local"}}`, "", false},
	} {
		common.DefaultHttpClient = &http.Client{Transport: 腾讯应答{t, input, tc.reply}}
		got, err := New腾讯翻译("local", "sample").E翻译(input, "en_US", "zh_CN")
		if got != tc.want || (err == nil) != tc.ok {
			t.Errorf("样本 %s 得到 %q 错误存在 %t", tc.reply, got, err != nil)
		}
	}
}
