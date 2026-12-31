package translate_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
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
	*httpclient.Ehttp
	endpoint string
	addr     string
}

// Get 记录查询参数并使用本地应答。
func (c *本地请求) Get(address string, headers ...any) (string, error) {
	c.addr = address
	return c.Ehttp.Get(c.endpoint, headers...)
}

// Post 记录原始地址，并将正文和请求头转发到本地测试服务器。
func (c *本地请求) Post(address string, body any, headers ...any) (string, error) {
	c.addr = address
	return c.Ehttp.Post(c.endpoint, body, headers...)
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

type 服务样本 struct {
	name   string
	svc    translate.E翻译模块
	format string
}

// 标签样本集 为每次测试构造独立的翻译服务，使用占位配置和本地应答。
func 标签样本集() []服务样本 {
	return []服务样本{
		{"百度", baidu.New百度翻译("sample", "sample"), `{"from":"zh","to":"en","trans_result":[{"src":"青禾","dst":%s}]}`},
		{"阿里云网页", aliyunweb.New阿里云免费翻译(), `{"data":{"translateText":%s}}`},
		{"搜狗", sogou.New搜狗免费翻译(), `{"dit":%s}`},
		{"必应", bing.New必应免费翻译(), `[{"translations":[{"text":%s}]}]`},
		{"DeepL", deepl.NewDeepL翻译("sample"), `{"translations":[{"text":%s}]}`},
		{"DeepL网页", deepl.NewDeepL免费翻译(), `{"result":{"texts":[{"text":%s}]}}`},
		{"有道", youdao.New有道翻译("sample", "sample"), `{"translation":%s}`},
		{"彩云", caiyun.New彩云小译("sample"), `{"target":%s}`},
		{"爱词霸", iciba.New爱词霸免费翻译(), `{"content":{"out":%s}}`},
	}
}

// Test翻译请求属性 在本地解码表单、JSON 和查询串，反查原始文本与语言标识。
func Test翻译请求属性(t *testing.T) {
	const lang = "custom+a&b=1#test"
	for _, tc := range 标签样本集() {
		t.Run(tc.name, func(t *testing.T) {
			received := make(chan 收到的请求, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					if tc.name == "必应" {
						io.WriteString(w, "local")
					} else {
						fmt.Fprintf(w, tc.format, `"本地译文"`)
					}
					return
				}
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
				fmt.Fprintf(w, tc.format, `"本地译文"`)
			}))
			defer server.Close()
			c := &本地请求{Ehttp: httpclient.NewHttp(), endpoint: server.URL}
			before := translatehttp.NewClient
			defer func() { translatehttp.NewClient = before }()
			translatehttp.NewClient = func() translatehttp.Client { return c }

			for _, text := range []string{"hello", "a+b & x=1 # 20%", "\"中文\"\n\\\t🌱", "x=@file:未指定", "\x00\x01\x7f"} {
				c.addr = ""
				testcheck.Result(tc.svc.E翻译(text, lang, "zh_CN")).Require(t, "本地译文", tc.name)
				u, err := url.Parse(c.addr)
				testcheck.Requiref(t, err == nil && u.Scheme == "https" && u.Host != "" && u.Fragment == "", "地址不是完整的 HTTPS 请求")
				got, from := 解码译文请求(t, tc.name, u, received)
				if got != text || !strings.EqualFold(from, lang) {
					t.Fatalf("输入 %q，解码后为 %q，源语言 %q", text, got, from)
				}
			}
		})
	}
}

// Test双语标签应答 经由本机 HTTP 服务重放状态码和应答正文，不能把失败或截断当作翻译成功。
func Test双语标签应答(t *testing.T) {
	before := translatehttp.NewClient
	defer func() { translatehttp.NewClient = before }()
	for _, tc := range 标签样本集() {
		t.Run(tc.name, func(t *testing.T) {
			full := fmt.Sprintf(tc.format, "\"Book #000386\"")
			for _, row := range []struct {
				label  string
				status int
				body   string
			}{
				{"请求受限", 429, full}, {"上游失败", 503, full},
				{"业务拒绝", 200, "{\"error\":\"local-example\"}"}, {"缺字段", 200, "{}"},
				{"空值", 200, fmt.Sprintf(tc.format, "null")}, {"网页错误", 200, "<html>稍后再试</html>"},
				{"截断", 200, full[:len(full)-1]},
				{"明确空译文", 200, fmt.Sprintf(tc.format, "\"\"")},
				{"转义", 201, fmt.Sprintf(tc.format, "\"Book\\n\\\"new\\\"\\\\📚\"")},
				{"令牌失败", 403, "denied"},
			} {
				token := row.status == http.StatusForbidden
				if token && tc.name != "必应" {
					continue
				}
				var hits atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					n := hits.Add(1)
					if tc.name == "必应" && n == 1 && !token {
						io.WriteString(w, "local")
						return
					}
					w.WriteHeader(row.status)
					io.WriteString(w, row.body)
				}))
				c := &本地请求{Ehttp: httpclient.NewHttp(), endpoint: server.URL}
				translatehttp.NewClient = func() translatehttp.Client { return c }
				got, err := tc.svc.E翻译("青禾书店", "zh_CN", "en_US")
				server.Close()
				ok := row.label == "明确空译文" || row.label == "转义"
				want := ""
				if row.label == "转义" {
					want = "Book\n\"new\"\\📚"
				}
				if (err == nil) != ok || got != want || err != nil && strings.Contains(err.Error(), "local-example") {
					t.Errorf("%s 得到 %q 和 %v", row.label, got, err)
				}
				expected := int32(1)
				if tc.name == "必应" && !token {
					expected = 2
				}
				testcheck.Equalf(t, hits.Load(), expected, "%s 请求次数", row.label)
			}
		})
	}
}

// Test拒绝空白配置 服务配置中有必填项全为空白时，不应将原文提交给翻译客户端。
func Test拒绝空白配置(t *testing.T) {
	sample := &translatetest.Sample{Fail: true}
	defer translatetest.Use(sample)()
	for _, blank := range []string{"", " ", "\t\n", "\u3000", "\u00a0"} {
		for _, svc := range []translate.E翻译模块{
			baidu.New百度翻译(blank, "sample"), baidu.New百度翻译("sample", blank),
			youdao.New有道翻译(blank, "sample"), youdao.New有道翻译("sample", blank),
			caiyun.New彩云小译(blank), deepl.NewDeepL翻译(blank),
		} {
			got, err := svc.E翻译("内部书目", "zh_CN", "en_US")
			testcheck.Checkf(t, got == "" && err != nil && len(sample.Actions) == 0, "%T 空白配置 %q 得到 %q 和 %v，请求次数 %d", svc, blank, got, err, len(sample.Actions))
		}
	}
}
