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

// checkModes 核对四种提醒字段，以及业务拒绝、无效响应和错误地址。
func checkModes(t *testing.T, content string, send func(*webhook.E钉钉机器人, int) error) {
	t.Helper()
	for mode, tc := range []struct {
		at, reply string
		ok        bool
	}{
		{"", `{"errcode":0}`, true},
		{`,"at":{"atMobiles":["demo"],"isAtAll":false}`, `{"errcode":1}`, false},
		{`,"at":{"atUserIds":["demo"],"isAtAll":false}`, "invalid", false},
		{`,"at":{"isAtAll":true}`, `{"errcode":0}`, true},
	} {
		t.Run("提醒方式"+strconv.Itoa(mode), func(t *testing.T) {
			err := send(localHook(t, "{"+content+tc.at+"}", tc.reply), mode)
			testcheck.Requiref(t, (err == nil) == tc.ok, "提醒方式 %d，错误 %v", mode, err)
		})
	}
	testcheck.Checkf(t, send(webhook.New钉钉机器人("%", "example"), 0) != nil, "无效地址应返回错误")
}

// TestE钉钉机器人_E发送文本消息 核对提醒方式、签名、内容和返回值。
func TestE钉钉机器人_E发送文本消息(t *testing.T) {
	checkModes(t, `"msgtype":"text","text":{"content":"就绪"}`, func(bot *webhook.E钉钉机器人, mode int) error {
		return bot.E发送文本消息("就绪", mode, "demo")
	})
}

// TestE钉钉机器人_E发送markdown消息 核对提醒方式、签名、标题、内容和返回值。
func TestE钉钉机器人_E发送markdown消息(t *testing.T) {
	checkModes(t, `"msgtype":"markdown","markdown":{"title":"通知","text":"**就绪**"}`, func(bot *webhook.E钉钉机器人, mode int) error {
		return bot.E发送markdown消息("通知", "**就绪**", mode, "demo")
	})
}
