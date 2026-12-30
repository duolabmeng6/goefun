package regex_test

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/regex"
)

// Test重复替换属性 对照标准库，检查复用对象时命中、未命中、分组引用和结果独立性。
func Test重复替换属性(t *testing.T) {
	var r regex.E正则表达式
	groups := 0
	replacements := []string{"", "中文", "$$", "$0", "$2-$1", "${id}#", "${missing}"}
	for _, repl := range replacements {
		if got, want := r.E替换(repl), regexp.MustCompile("").ReplaceAllString("", repl); got != want {
			t.Fatalf("零值替换 %q 得到 %q，期望 %q", repl, got, want)
		}
	}
	for _, text := range []string{"", "Go", "A2 b5", "订单 66 号", "a\nbb", "a\x00b\xff"} {
		for _, pattern := range []string{"", `(?P<id>\d+)`, `(?i)([a-z])(\d)`, `(\p{Han}+)(\d*)`, `(q)?a`, `(?m)^.`, `从未命中`} {
			ref := regexp.MustCompile(pattern)
			want := ref.FindAllStringSubmatch(text, -1)
			if len(want) > 0 {
				groups = len(want[0])
			}
			if r.E创建(pattern, text) != (len(want) > 0) || r.E取匹配数量() != len(want) || r.E取子匹配数量() != groups {
				t.Fatalf("表达式 %q 输入 %q 匹配数量错误", pattern, text)
			}
			for _, repl := range replacements {
				if got, w := r.E替换(repl), ref.ReplaceAllString(text, repl); got != w {
					t.Fatalf("%q 在 %q 替换 %q 得到 %q，期望 %q", pattern, text, repl, got, w)
				}
			}
			if !reflect.DeepEqual(r.GetResult(), want) {
				t.Fatalf("替换后匹配结果与 %q 在 %q 的结果不符", pattern, text)
			}
		}
	}
}

// Test编译失败后重建 语法错误触发 panic 后，替换不能沿用旧表达式，随后可正常重建。
func Test编译失败后重建(t *testing.T) {
	r, _ := regex.New正则表达式("旧", "旧内容")
	mustPanic := func(action func()) {
		t.Helper()
		defer func() {
			testcheck.Checkf(t, recover() != nil, "未触发预期的 panic")
		}()
		action()
	}
	mustPanic(func() { r.E创建("(", "旧文本") })
	mustPanic(func() { r.E替换("新") })
	testcheck.Requiref(t, r.E创建("旧", "旧文本") && r.E替换("新") == "新文本", "重新创建未更新替换内容")
}
