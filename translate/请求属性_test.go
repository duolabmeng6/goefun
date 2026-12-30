package translate_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v2/translate"
	"github.com/duolabmeng6/goefun/v2/translate/aliyunweb"
	"github.com/duolabmeng6/goefun/v2/translate/baidu"
	"github.com/duolabmeng6/goefun/v2/translate/bing"
	"github.com/duolabmeng6/goefun/v2/translate/caiyun"
	"github.com/duolabmeng6/goefun/v2/translate/deepl"
	"github.com/duolabmeng6/goefun/v2/translate/iciba"
	"github.com/duolabmeng6/goefun/v2/translate/sogou"
	"github.com/duolabmeng6/goefun/v2/translate/youdao"
)

type 本地请求 struct {
	endpoint string
	addr     string
}

// Get 记录查询参数并返回本地占位令牌。
func (c *本地请求) Get(address string, _ ...any) (string, error) {
	c.addr = address
	return "local", nil
}

// Post 记录原始地址，并将正文和请求头转发到本地测试服务器。
func (c *本地请求) Post(address string, body any, headers ...any) (string, error) {
	c.addr = address
	return httpclient.NewHttp().Post(c.endpoint, body, headers...)
}

type 收到的请求 struct {
	header http.Header
	body   []byte
}

// 解码译文请求 按各服务的字段名取出待翻译文本和源语言，不依赖表单参数顺序。
func 解码译文请求(t *testing.T, name string, u *url.URL, received <-chan 收到的请求) (string, string) {
	t.Helper()
	q := u.Query()
	switch name {
	case "百度":
		return q.Get("q"), q.Get("from")
	case "阿里云网页":
		return q.Get("query"), q.Get("srcLang")
	case "搜狗":
		return q.Get("keyword"), q.Get("transfrom")
	}
	var r 收到的请求
	select {
	case r = <-received:
	default:
		t.Fatal("未收到请求")
	}
	switch name {
	case "DeepL", "爱词霸", "有道":
		form, err := url.ParseQuery(string(r.body))
		if err != nil || !strings.HasPrefix(r.header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			t.Fatal("表单编码错误")
		}
		if name == "DeepL" {
			return form.Get("text"), form.Get("source_lang")
		}
		return form.Get("q"), form.Get("from")
	}
	if !json.Valid(r.body) || !strings.HasPrefix(r.header.Get("Content-Type"), "application/json") {
		t.Fatal("JSON 无效")
	}
	switch name {
	case "必应":
		var items []map[string]string
		if json.Unmarshal(r.body, &items) != nil || len(items) != 1 || r.header.Get("Authorization") != "Bearer local" {
			t.Fatal("段数或授权头错误")
		}
		return items[0]["Text"], q.Get("from")
	case "彩云":
		var doc struct {
			Source string `json:"source"`
			Pair   string `json:"trans_type"`
		}
		testcheck.NoError(t, json.Unmarshal(r.body, &doc))
		return doc.Source, strings.TrimSuffix(doc.Pair, "2zh")
	case "DeepL网页":
		var doc struct {
			ID     int64 `json:"id"`
			Params struct {
				Timestamp int64 `json:"timestamp"`
				Texts     []struct {
					Text string `json:"text"`
				} `json:"texts"`
				Lang map[string]string `json:"lang"`
			} `json:"params"`
		}
		if err := json.Unmarshal(r.body, &doc); err != nil || len(doc.Params.Texts) == 0 {
			t.Fatalf("文本或请求结构有误 %v", err)
		}
		if doc.ID < 8_300_000_000 || doc.ID >= 8_300_099_999 || doc.Params.Timestamp < 1<<32 {
			t.Fatal("请求编号或毫秒时间戳错误")
		}
		return doc.Params.Texts[0].Text, doc.Params.Lang["source_lang_user_selected"]
	}
	t.Fatal("未知服务", name)
	return "", ""
}

// Test翻译请求属性 在本地解码表单、JSON 和查询串，反查原始文本与语言标识。
func Test翻译请求属性(t *testing.T) {
	const lang = "custom+a&b=1#test"
	for _, tc := range []struct {
		name string
		svc  translate.E翻译模块
	}{
		{"百度", baidu.New百度翻译("sample", "sample")},
		{"阿里云网页", aliyunweb.New阿里云免费翻译()},
		{"搜狗", sogou.New搜狗免费翻译()},
		{"必应", bing.New必应免费翻译()},
		{"DeepL", deepl.NewDeepL翻译("sample")},
		{"DeepL网页", deepl.NewDeepL免费翻译()},
		{"有道", youdao.New有道翻译("sample", "sample")},
		{"彩云", caiyun.New彩云小译("sample")},
		{"爱词霸", iciba.New爱词霸免费翻译()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			received := make(chan 收到的请求, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				select {
				case received <- 收到的请求{r.Header, body}:
				default:
					t.Error("重复提交")
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				io.WriteString(w, "{}")
			}))
			defer server.Close()
			c := &本地请求{endpoint: server.URL}
			before := translatehttp.NewClient
			defer func() { translatehttp.NewClient = before }()
			translatehttp.NewClient = func() translatehttp.Client { return c }

			for _, text := range []string{"hello", "a+b & x=1 # 20%", "\"中文\"\n\\\t🌱", "x=@file:未指定", "\x00\x01\x7f"} {
				c.addr = ""
				if _, err := tc.svc.E翻译(text, lang, "zh_CN"); err != nil {
					t.Fatal(err)
				}
				u, err := url.Parse(c.addr)
				if err != nil || u.Scheme != "https" || u.Host == "" || u.Fragment != "" {
					t.Fatal("地址不是完整的 HTTPS 请求")
				}
				got, from := 解码译文请求(t, tc.name, u, received)
				if got != text || !strings.EqualFold(from, lang) {
					t.Fatalf("输入 %q，解码后为 %q，源语言 %q", text, got, from)
				}
			}
		})
	}
}
