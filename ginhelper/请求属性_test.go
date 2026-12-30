package ginhelper_test

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/duolabmeng6/goefun/v2/ginhelper"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test参数来源属性 JSON 可反复读取，表单和查询按首值合并，查询参数具有最高合并优先级。
func Test参数来源属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	for _, value := range []string{"", "hello", "中文", "&=+% ?", "👩‍💻\n", "\x00"} {
		body, e := json.Marshal(map[string]string{"name": value, "shared": "body"})
		testcheck.NoError(t, e)
		form := url.Values{"name": {value, "later"}, "shared": {"body"}}
		query := url.Values{"shared": {"query", "later"}, "q": {value}}
		for _, tc := range []struct{ kind, body, source string }{
			{"application/json; charset=utf-8", string(body), "json"},
			{"application/x-www-form-urlencoded", form.Encode(), "post"},
			{"application/json", "null", ""},
			{"application/json", "{", ""},
		} {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/?"+query.Encode(), strings.NewReader(tc.body))
			c.Request.Header.Set("Content-Type", tc.kind)
			want := map[string]any{"shared": "query", "q": value}
			if tc.source != "" {
				want["name"] = value
			}
			for i := 0; i < 3; i++ {
				if got := ginhelper.IAll(c); !reflect.DeepEqual(got, want) {
					t.Fatalf("%s 第 %d 次得到 %#v，期望 %#v", tc.kind, i, got, want)
				}
				if tc.source != "" {
					if got := ginhelper.I(c, tc.source+".name", ""); got != value {
						t.Fatalf("重复取值 %q，期望 %q", got, value)
					}
					if got := ginhelper.I(c, "shared", ""); got != "query" {
						t.Fatalf("自动取值 %q", got)
					}
				}
			}
		}
	}
}

// Test无效请求属性 参数类型错误或表单损坏时返回错误，不写入文件。
func Test无效请求属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	type fields struct {
		Key string `i:"get.key"`
	}
	for _, kind := range []string{"", "application/json", "multipart/form-data", "multipart/form-data; boundary=x"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/?key=go", strings.NewReader("broken"))
		c.Request.Header.Set("Content-Type", kind)
		for _, dst := range []any{nil, (*fields)(nil), 1, new(int)} {
			if ginhelper.Verify(c, dst) == nil {
				t.Fatalf("接受了 %T", dst)
			}
		}
		if paths, errs := ginhelper.E获取多个文件(c, "file", t.TempDir()); len(paths) != 0 || len(errs) != 1 || errs[0] == nil {
			t.Fatalf("%q 返回 %v %v", kind, paths, errs)
		}
	}
}

// Test结构复制属性 非指针、字段不足、私有字段和不匹配均返回错误，不提前修改目标。
func Test结构复制属性(t *testing.T) {
	type record struct {
		A int
		B string
	}
	type private struct {
		A      int
		hidden string
	}
	dst := record{3, "keep"}
	for _, src := range []any{nil, (*record)(nil), 0, &struct {
		A int
		C string
	}{1, "x"}, &struct {
		A int
		B uint
	}{1, 2}, &struct {
		A int
		B string
		C int
	}{1, "x", 2}} {
		if ginhelper.CopyStruct(src, &dst) == nil || dst != (record{3, "keep"}) {
			t.Fatalf("源 %T 处理后得到 %+v", src, dst)
		}
	}
	for _, bad := range []any{nil, (*record)(nil), &struct{ A int }{}} {
		if ginhelper.CopyStruct(&dst, bad) == nil {
			t.Fatalf("接受了目标 %T", bad)
		}
	}
	var x private
	testcheck.Requiref(t, ginhelper.CopyStruct(&private{1, "x"}, &x) != nil && x.A == 0, "不应复制私有字段或留下部分结果")
}

// Test路由请求独立属性 同一个路由处理一组请求时，每次使用独立的请求结构体，缺失的输入不会沿用上次结果。
func Test路由请求独立属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	type req struct {
		Name string `i:"get.name" default:"默认"`
	}
	var received []*req
	handler := ginhelper.AutoVerifyHandler(func(c *gin.Context, r *req) {
		received = append(received, r)
		c.String(200, "%s", r.Name)
	})
	var expected []string
	for _, name := range []string{"A", "", "李四", "a+b", "", "名字"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("GET", "/?name="+url.QueryEscape(name), nil)
		handler(c)
		if name == "" {
			name = "默认"
		}
		expected = append(expected, name)
		if rec.Body.String() != name || len(received) != len(expected) {
			t.Fatalf("回显 %q，期望 %q", rec.Body.String(), name)
		}
		for i, prev := range received {
			testcheck.Requiref(t, prev.Name == expected[i], "复用了之前的请求")
		}
	}
}

// Test标签选择属性 只在 i 标签为空或缺失时选用 json 标签，指定参数没有值时使用默认值。
func Test标签选择属性(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	type params struct {
		First    string `i:"get.first" json:"other" default:"甲"`
		Empty    string `i:"" json:"empty" default:"乙"`
		Absent   string `json:"absent" default:"乙"`
		Untagged string
	}
	values := []string{"", "0", "文本", "a + b&=?"}
	for _, first := range values {
		for _, other := range values {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			q := url.Values{"first": {first}, "other": {"次选"}, "empty": {other}, "absent": {other}, "Untagged": {"改变"}}
			c.Request = httptest.NewRequest("GET", "/?"+q.Encode(), nil)
			want := params{first, other, other, "保留"}
			if first == "" {
				want.First = "甲"
			}
			if other == "" {
				want.Empty, want.Absent = "乙", "乙"
			}
			got := params{Untagged: "保留"}
			if err := ginhelper.Verify(c, &got); err != nil || got != want {
				t.Fatalf("查询 %v，得到 %+v，期望 %+v，错误 %v", q, got, want, err)
			}
		}
	}
}
