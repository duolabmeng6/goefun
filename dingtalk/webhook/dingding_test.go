package webhook_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dingtalk/webhook"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// localHook 用本地回调核对签名字段和消息内容，返回指定的服务端应答。
func localHook(t *testing.T, body, reply string) *webhook.E钉钉机器人 {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || q.Get("access_token") != "demo" || q.Get("sign") == "" {
			t.Error("请求头或签名参数缺失")
		}
		if stamp, err := strconv.ParseInt(q.Get("timestamp"), 10, 64); err != nil || stamp <= 0 {
			t.Errorf("时间戳错误 %v", err)
		}
		var got, want interface{}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal([]byte(body), &want); err != nil {
			t.Error(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("消息 %v，期望 %v", got, want)
		}
		io.WriteString(w, reply)
	}))
	t.Cleanup(server.Close)
	return webhook.New钉钉机器人(server.URL+"?access_token=demo", "example")
}

// TestNew钉钉机器人 构造时保存地址与密钥。
func TestNew钉钉机器人(t *testing.T) {
	bot := webhook.New钉钉机器人("local", "demo")
	testcheck.Requiref(t, bot.WebHookUrl == "local" && bot.Secret == "demo", "配置未保留")
}

// TestE钉钉机器人_E发送文本消息 核对四种提醒方式、无效地址和业务错误与解析失败。
func TestE钉钉机器人_E发送文本消息(t *testing.T) {
	t.Run("提醒方式0", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"text","text":{"content":"就绪"}}`, `{"errcode":0}`)
		err := bot.E发送文本消息("就绪", 0, "demo")
		testcheck.NoError(t, err)
	})
	t.Run("提醒方式1", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"text","text":{"content":"就绪"},"at":{"atMobiles":["demo"],"isAtAll":false}}`, `{"errcode":1}`)
		err := bot.E发送文本消息("就绪", 1, "demo")
		testcheck.Requiref(t, err != nil, "服务端返回错误时应报告失败")
	})
	t.Run("提醒方式2", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"text","text":{"content":"就绪"},"at":{"atUserIds":["demo"],"isAtAll":false}}`, `invalid`)
		err := bot.E发送文本消息("就绪", 2, "demo")
		testcheck.Requiref(t, err != nil, "服务端返回错误时应报告失败")
	})
	t.Run("提醒方式3", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"text","text":{"content":"就绪"},"at":{"isAtAll":true}}`, `{"errcode":0}`)
		err := bot.E发送文本消息("就绪", 3, "demo")
		testcheck.NoError(t, err)
	})
	bot := webhook.New钉钉机器人("%", "example")
	if err := bot.E发送文本消息("内容", 0); err == nil {
		t.Error("无效地址应返回错误")
	}
}

// TestE钉钉机器人_E发送markdown消息 核对四种提醒方式、无效地址和只读响应体的行为。
func TestE钉钉机器人_E发送markdown消息(t *testing.T) {
	t.Run("提醒方式0", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"markdown","markdown":{"title":"通知","text":"**就绪**"}}`, `{"errcode":0}`)
		err := bot.E发送markdown消息("通知", "**就绪**", 0, "demo")
		testcheck.NoError(t, err)
	})
	t.Run("提醒方式1", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"markdown","markdown":{"title":"通知","text":"**就绪**"},"at":{"atMobiles":["demo"],"isAtAll":false}}`, `{"errcode":1}`)
		err := bot.E发送markdown消息("通知", "**就绪**", 1, "demo")
		testcheck.NoError(t, err)
	})
	t.Run("提醒方式2", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"markdown","markdown":{"title":"通知","text":"**就绪**"},"at":{"atUserIds":["demo"],"isAtAll":false}}`, `invalid`)
		err := bot.E发送markdown消息("通知", "**就绪**", 2, "demo")
		testcheck.NoError(t, err)
	})
	t.Run("提醒方式3", func(t *testing.T) {
		bot := localHook(t, `{"msgtype":"markdown","markdown":{"title":"通知","text":"**就绪**"},"at":{"isAtAll":true}}`, `{"errcode":0}`)
		err := bot.E发送markdown消息("通知", "**就绪**", 3, "demo")
		testcheck.NoError(t, err)
	})
	bot := webhook.New钉钉机器人("%", "example")
	if err := bot.E发送markdown消息("通知", "内容", 0); err == nil {
		t.Error("无效地址应返回错误")
	}
}
