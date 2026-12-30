package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/logger"
)

// Test流式配置属性 只用不完整配置触发本地参数校验。构造器不应改写日志策略，返回后也不保留配置文本。
func Test流式配置属性(t *testing.T) {
	saved := logger.GetLogger()
	defer logger.SetLogger(saved)
	bot := NewEDingtalkBot()
	handler := func(context.Context, *chatbot.BotCallbackDataModel) ([]byte, error) { return nil, nil }
	for _, pair := range [][2]string{{"", ""}, {"", "secret-fixture"}, {"demo-fixture", ""}} {
		if err := bot.E创建机器人(pair[0], pair[1], handler); err == nil {
			t.Fatal("配置无效时仍启动")
		}
		testcheck.Requiref(t, logger.GetLogger() == saved, "创建方法改写 SDK 全局日志器")
		testcheck.Requiref(t, !strings.Contains(fmt.Sprintf("%+v", bot), "fixture"), "实例保留配置文本")
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := bot.E创建机器人("", "", handler); err == nil {
				t.Error("未校验空凭据")
			}
		}()
	}
	wg.Wait()
}

// Test令牌应答属性 仅成功的完整 JSON 产生令牌。接口返回短期限时不得沿用 7100 秒，失败不覆盖其他键。
func Test令牌应答属性(t *testing.T) {
	old, err := os.Getwd()
	testcheck.NoError(t, err)
	if err = os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(old); err != nil {
			t.Error(err)
		}
	}()
	for i, tc := range []struct {
		body, want string
		hits       int32
	}{
		{`{"access_token":"t","expires_in":7200,"errcode":0}`, "t", 1},
		{`{"access_token":"t","expires_in":1}`, "t", 2},
		{`{"access_token":"t","expires_in":0}`, "", 2},
		{`{"access_token":"t","expires_in":-1}`, "", 2},
		{`{"access_token":"t","errcode":1}`, "", 2},
		{`{"access_token":"t","errcode":"40001"}`, "", 2},
		{`{"access_token":"t"} []`, "", 2},
		{`{"access_token":"t"`, "", 2},
		{`{"access_token":12}`, "", 2},
		{`{"access_token":"t","text":"` + strings.Repeat("x", 1<<20) + `"}`, "", 2},
	} {
		var count atomic.Int32
		done := localAPI(func(w http.ResponseWriter, r *http.Request) { count.Add(1); io.WriteString(w, tc.body) })
		for k := 0; k < 2; k++ {
			if got := E钉钉取Token(fmt.Sprint(i), "demo"); got != tc.want {
				t.Errorf("场景 %d 第 %d 次返回异常", i, k)
			}
		}
		done()
		if count.Load() != tc.hits {
			t.Errorf("场景 %d 请求 %d 次，期望 %d 次", i, count.Load(), tc.hits)
		}
	}
}

// Test上传边界属性 检查零字节、任意二进制、特殊文件名、失败应答以及错误文本中的会话信息。
func Test上传边界属性(t *testing.T) {
	dir := t.TempDir()
	const token = "fixture+value/"
	for _, n := range []int{0, 1, 65537, 1048577} {
		data := bytes.Repeat([]byte{255, 0, 13, 10}, n/4+1)[:n]
		name := fmt.Sprintf("示例&项=%d.bin", n)
		path := filepath.Join(dir, name)
		testcheck.NoError(t, os.WriteFile(path, data, 0600))
		for _, code := range []int{0, 40001} {
			done := localAPI(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("access_token") != token || r.ContentLength <= int64(n) || r.FormValue("type") != "file" {
					t.Error("请求参数错误")
				}
				f, h, err := r.FormFile("media")
				if err != nil {
					t.Error(err)
					return
				}
				defer f.Close()
				got, err := io.ReadAll(f)
				if err != nil || !bytes.Equal(data, got) || h.Filename != name {
					t.Errorf("上传后长度或名称变化 %d", n)
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"media_id": "ok", "errcode": code, "errmsg": "denied " + url.QueryEscape(token)}); err != nil {
					t.Error(err)
				}
			})
			id, err := E钉钉上传文件(token, path)
			done()
			if code == 0 {
				if err != nil || id != "ok" {
					t.Fatalf("上传 %d 字节失败", n)
				}
			} else if err == nil || id != "" || strings.Contains(err.Error(), "fixture") {
				t.Fatal("错误应答被当作成功或错误信息未脱敏")
			}
		}
	}
}

// Test接口重定向属性 接口不应继续访问响应中指定的第二个地址。
func Test接口重定向属性(t *testing.T) {
	var extra atomic.Int32
	done := localAPI(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media/upload" {
			http.Redirect(w, r, "/ignored", http.StatusFound)
			return
		}
		extra.Add(1)
		io.WriteString(w, `{"media_id":"invalid"}`)
	})
	defer done()
	path := filepath.Join(t.TempDir(), "upload.bin")
	testcheck.NoError(t, os.WriteFile(path, nil, 0600))
	if id, err := E钉钉上传文件("demo", path); err == nil || id != "" || extra.Load() != 0 {
		t.Fatal("上传不应跟随重定向")
	}
}
