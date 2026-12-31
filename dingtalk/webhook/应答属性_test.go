package webhook_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dingtalk/webhook"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test消息应答属性 两类通知均核对 HTTP 状态和业务码。失败信息不回显服务端响应或签名请求地址。
func Test消息应答属性(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		ok     bool
	}{
		{200, `{"errcode":0}`, true},
		{503, `{"errcode":0}`, false},
		{200, `{"errcode":1,"errmsg":"private-fixture"}`, false},
		{200, "null", false},
		{200, "{}", false},
		{200, "bad", false},
		{200, `{"errcode":"0"}`, true},
		{200, `{"errcode":null}`, false},
		{200, `{"errcode":false}`, false},
		{200, `{"errcode":"310000"}`, false},
		{200, strings.Repeat(" ", 1<<20) + `{"errcode":0}`, false},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body)
		}))
		bot := webhook.New钉钉机器人(server.URL+"?access_token=private-fixture", "test")
		for _, err := range []error{bot.E发送文本消息("local", 0), bot.E发送markdown消息("标题", "local", 0)} {
			if (err == nil) != tc.ok || err != nil && strings.Contains(err.Error(), "private-fixture") {
				t.Errorf("状态 %d 应答未正确处理", tc.status)
			}
		}
		server.Close()
	}
	for _, address := range []string{"%xx?access_token=private-fixture", "fake://local?access_token=private-fixture"} {
		bot := webhook.New钉钉机器人(address, "test")
		if err := bot.E发送文本消息("local", 0); err == nil || strings.Contains(err.Error(), "private-fixture") {
			t.Error("错误返回含请求地址或未报错")
		}
	}
}

// Test消息跳转属性 不把正文和签名地址转发到第二个端点。两类通知都报告未送达。
func Test消息跳转属性(t *testing.T) {
	var forwarded atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hook" {
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
			return
		}
		forwarded.Add(1)
		io.WriteString(w, `{"errcode":0}`)
	}))
	defer server.Close()
	bot := webhook.New钉钉机器人(server.URL+"/hook", "test")
	testcheck.Checkf(t, bot.E发送文本消息("local", 0) != nil, "文本跳转应报告失败")
	testcheck.Checkf(t, bot.E发送markdown消息("local", "message", 0) != nil, "Markdown 跳转应报告失败")
	testcheck.Requiref(t, forwarded.Load() == 0, "发生了第二次请求")
}
