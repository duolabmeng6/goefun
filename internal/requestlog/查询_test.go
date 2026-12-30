package requestlog_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/requestlog"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test查询脱敏属性 核对大小写、重复值、转义名称和错误编码，重复处理结果保持不变。
func Test查询脱敏属性(t *testing.T) {
	for _, name := range []string{"Token", "access_token", "access-token", "api.key", "%70wd", "APP_SECRET", "Authorization", "session_id", "Cookie", "signature", "password", "clientCredential", "code", "ticket", "sign"} {
		for _, val := range []string{"演示值", "a+b&c", "x=y", "%00", "one/two"} {
			encoded := url.QueryEscape(val)
			got := requestlog.Query("q=go&" + name + "=" + encoded + "&" + name + "=" + encoded)
			fields, err := url.ParseQuery(got)
			if err != nil || fields.Get("q") != "go" || strings.Contains(got, encoded) || !strings.Contains(got, "REDACTED") || requestlog.Query(got) != got {
				t.Fatalf("名称 %q 脱敏错误", name)
			}
		}
	}
	for _, raw := range []string{"", "q=go", "b=3&a=1&b=2", "q=%E4%B8%AD%E6%96%87"} {
		testcheck.Requiref(t, requestlog.Query(raw) == raw, "普通查询串被修改")
	}
	for _, raw := range []string{"%zz=x", "q=bad%", "x=y;token=x"} {
		testcheck.Requiref(t, requestlog.Query(raw) == "REDACTED", "损坏的编码未隐藏")
	}
}

// 隐藏查询参数中的演示凭据。
func ExampleQuery() {
	fmt.Println(requestlog.Query("q=go&token=example"))
	// Output:
	// q=go&token=REDACTED
}
