package webhook_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/dingtalk/webhook"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test提醒与查询属性 在回环地址逐个验证签名查询参数的往返、提醒选择和文本转义，不向真实平台发送请求。
func Test提醒与查询属性(t *testing.T) {
	type delivery struct {
		path    string
		query   url.Values
		message map[string]any
	}
	requests := make(chan delivery, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data map[string]any
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
		}
		requests <- delivery{r.URL.Path, r.URL.Query(), data}
		io.WriteString(w, `{"errcode":0}`)
	}))
	defer server.Close()
	const secret = "本地示例+/"
	const value = "你好🌱\r\n \\\"<>&?+"
	targets := []string{"甲", "a+b@example.invalid"}
	for _, suffix := range []string{"", "?access_token=test%2Bvalue&k=1&k=2", "?sign=before&timestamp=old#note"} {
		bot := webhook.New钉钉机器人(server.URL+"/hook"+suffix, secret)
		for _, kind := range []string{"text", "markdown"} {
			for mode := -1; mode <= 4; mode++ {
				var err error
				section := map[string]any{"content": value}
				if kind == "text" {
					err = bot.E发送文本消息(value, mode, targets...)
				} else {
					section = map[string]any{"title": "标题", "text": value}
					err = bot.E发送markdown消息("标题", value, mode, targets...)
				}
				testcheck.NoError(t, err)
				got := <-requests
				expected := map[string]any{"msgtype": kind, kind: section}
				if mode == 1 || mode == 2 {
					key := []string{"", "atMobiles", "atUserIds"}[mode]
					expected["at"] = map[string]any{key: []any{targets[0], targets[1]}, "isAtAll": false}
				} else if mode == 3 {
					expected["at"] = map[string]any{"isAtAll": true}
				}
				if !reflect.DeepEqual(got.message, expected) {
					t.Errorf("%s 提醒方式 %d 内容不符 %v", kind, mode, got.message)
				}
				q := got.query
				timestamp := q.Get("timestamp")
				if _, err := strconv.ParseInt(timestamp, 10, 64); err != nil || len(q["timestamp"]) != 1 || len(q["sign"]) != 1 || got.path != "/hook" {
					t.Fatalf("地址尾部 %q 的签名或路径不完整", suffix)
				}
				mac := hmac.New(sha256.New, []byte(secret))
				fmt.Fprint(mac, timestamp, "\n", secret)
				if q.Get("sign") != base64.StdEncoding.EncodeToString(mac.Sum(nil)) {
					t.Fatal("查询解析改变了签名")
				}
				delete(q, "timestamp")
				delete(q, "sign")
				if suffix == "?access_token=test%2Bvalue&k=1&k=2" {
					if q.Get("access_token") != "test+value" || !reflect.DeepEqual(q["k"], []string{"1", "2"}) {
						t.Fatal("已有查询参数丢失")
					}
				} else if len(q) != 0 {
					t.Fatal("意外参数")
				}
			}
		}
	}
}
