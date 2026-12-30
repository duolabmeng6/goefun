package env_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/duolabmeng6/goefun/v2/env"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test环境默认值属性 逐项比较缺失、显式空值和非空值，包含单个默认值和多个候选值。
func Test环境默认值属性(t *testing.T) {
	const key = "GOEFUN_TEST_DEFAULT_VALUE"
	t.Setenv(key, "")
	for i := 0; i < 32; i++ {
		def := fmt.Sprintf("默认值%d", i)
		for _, state := range []string{"缺失", "", " ", "0", "值=甲", "二\n三"} {
			want := state
			if state == "缺失" {
				testcheck.NoError(t, os.Unsetenv(key))
				want = ""
			} else if !env.E写环境变量(key, state) {
				t.Fatal("环境变量写入失败")
			}
			if got := env.E读环境变量(key); got != want {
				t.Fatalf("无默认值 %q 得到 %q", state, got)
			}
			if want == "" {
				want = def
			}
			if env.Env(key, def) != want || env.E读环境变量(key, def) != want || env.E读环境变量(key, def, "第二候选") != want {
				t.Fatalf("状态 %q 首个默认值 %q 应得到 %q", state, def, want)
			}
		}
	}
}
