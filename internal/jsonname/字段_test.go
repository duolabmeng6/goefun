package jsonname_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/jsonname"
)

// 只改字段名，保留商品编号和正文。
func ExampleApply() {
	fmt.Println(string(jsonname.Apply([]byte("{\"unit_price\":980,\"note\":\"unit_price\"}"), true)))
	// Output: {"unitPrice":980,"note":"unit_price"}
}

// TestApply 对照旧版的非重叠匹配与下划线分词，穷举短字段名，连同原样保留的特殊字符一起检查。
func TestApply(t *testing.T) {
	pairs := regexp.MustCompile("([a-zA-Z0-9_])([A-Z])")
	const chars = "AzB0_"
	for i := range 19531 {
		name := ""
		for j := i; j > 0; j = (j - 1) / len(chars) {
			name += string(chars[(j-1)%len(chars)])
		}
		var camel string
		for word := range strings.SplitSeq(name, "_") {
			if word != "" {
				camel += strings.ToUpper(word[:1]) + word[1:]
			}
		}
		if camel != "" {
			camel = strings.ToLower(camel[:1]) + camel[1:]
		}
		snake := strings.ToLower(pairs.ReplaceAllString(name, "${1}_${2}"))
		input := []byte(fmt.Sprintf("{%q:%q,\"a\\\"b_Id\":\"字段:标题\",\"中_A\":-0}", name, name))
		saved := bytes.Clone(input)
		for k, want := range []string{snake, camel} {
			got := jsonname.Apply(input, k == 1)
			w := bytes.Replace(saved, []byte(fmt.Sprintf("%q:", name)), []byte(fmt.Sprintf("%q:", want)), 1)
			if !bytes.Equal(got, w) || !json.Valid(got) || !bytes.Equal(input, saved) {
				t.Fatalf("%s 期望 %s 得到 %s", saved, w, got)
			}
		}
	}
}
