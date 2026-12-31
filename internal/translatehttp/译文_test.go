package translatehttp_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"unicode/utf8"

	"github.com/duolabmeng6/goefun/v2/internal/translatehttp"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// 取第一段译文，并保留响应里的换行。
func ExampleText() {
	body := `{"translations":[{"text":"你好\n世界"}]}`
	text, err := translatehttp.Text(&translatetest.Sample{}, body, nil, "translations", "0", "text")
	if err != nil {
		panic(err)
	}
	fmt.Println(text)
	// Output:
	// 你好
	// 世界
}

// Test译文字段 验证文本、数字、数组原文和重复字段。数组只读取第一项。
func Test译文字段(t *testing.T) {
	for _, tc := range []struct {
		body string
		path []string
		want string
	}{
		{`{"translation": ["甲", "乙"]}`, []string{"translation"}, `["甲", "乙"]`},
		{`{"target":{ "k" : 123 }}`, []string{"target"}, `{ "k" : 123 }`},
		{`{"other":[1],"target":"\u4e2d\n\"文","target":"忽略"}`, []string{"target"}, "中\n\"文"},
		{`{"target":false}`, []string{"target"}, "false"},
		{`{"target":314159265358979323846}`, []string{"target"}, "314159265358979323846"},
		{`{"target":1.02e+5}`, []string{"target"}, "102000"},
		{`{"data":{},"data":{"text":"英语"}}`, []string{"data", "text"}, "英语"},
		{`{"data":null,"data":{"text":"目标"}}`, []string{"data", "text"}, "目标"},
		{`[{"translations":[{"text":"甲"},{"text":"乙"}]}]`, []string{"0", "translations", "0", "text"}, "甲"},
		{`[{},{"text":"乙"}]`, []string{"0", "text"}, ""},
		{`{"Target":"甲"}`, []string{"target"}, ""},
		{`{"target":null}`, []string{"target"}, ""},
		{`{"target":[`, []string{"target"}, ""},
		{`{"other":!`, []string{"target"}, ""},
		{`{?,`, []string{"target"}, ""},
		{``, []string{"target"}, ""},
	} {
		if got, err := translatehttp.Text(&translatetest.Sample{}, tc.body, nil, tc.path...); got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("响应 %q 路径 %q 得到 %q，期望 %q", tc.body, tc.path, got, tc.want)
		}
	}
}

// Fuzz标签边界 只有完整的 JSON 响应能给标签赋值，保留空字符串与重复字段的首次完整匹配。
func Fuzz标签边界(f *testing.F) {
	f.Add("新书\n\"中文\"📚", uint32(1))
	f.Add("", uint32(0))
	f.Add(`A\B & 香`, uint32(31))
	f.Fuzz(func(t *testing.T, text string, n uint32) {
		if _, err := translatehttp.Text(&translatetest.Sample{}, text, nil, "data", "0", "text"); err == nil && !json.Valid([]byte(text)) {
			t.Fatal("无效 JSON 被接受")
		}
		if !utf8.ValidString(text) {
			return
		}
		quoted, _ := json.Marshal(text)
		body := `{"data":{},"data":[{"text":` + string(quoted) + `}],"data":[{"text":"忽略"}],"info":{"extra":0}}`
		parse := func(s string) (string, error) {
			return translatehttp.Text(&translatetest.Sample{}, s, nil, "data", "0", "text")
		}
		if got, err := parse(body); err != nil || got != text {
			t.Fatalf("完整译文得到 %q 和 %v", got, err)
		}
		for _, v := range []string{body[:uint(n)%uint(len(body))], body[:len(body)-1], body + "{}"} {
			if got, err := parse(v); got != "" || err == nil {
				t.Fatalf("不完整或拼接响应得到 %q 和 %v", got, err)
			}
		}
	})
}
