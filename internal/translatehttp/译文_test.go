package translatehttp_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v3/internal/translatehttp"
)

// 取第一段译文，并保留响应里的换行。
func ExampleText() {
	body := `{"translations":[{"text":"你好\n世界"}]}`
	fmt.Println(translatehttp.Text(body, "translations", "0", "text"))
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
		if got := translatehttp.Text(tc.body, tc.path...); got != tc.want {
			t.Errorf("响应 %q 路径 %q 得到 %q，期望 %q", tc.body, tc.path, got, tc.want)
		}
	}
}
