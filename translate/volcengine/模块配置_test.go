package volcengine

import (
	"errors"
	"net/http"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNew火山翻译 验证火山翻译的语言映射和初始化参数约定。
func TestNew火山翻译(t *testing.T) {
	svc := New火山翻译("", "")
	testcheck.DeepEqual(t, svc.E取初始化参数(), []string{"AccessKey", "SecretKey"})
	testcheck.Checkf(t, svc.E语言转转换键值["English"] == "en", "英语映射不符")
}

// Test火山翻译_配置检查 缺少凭据或只有空白时返回错误及空译文，不应提交原文。
func Test火山翻译_配置检查(t *testing.T) {
	original := translationClient
	defer func() { translationClient = original }()
	translationClient = &http.Client{Transport: 本机传输(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		t.Error("不应提交正文")
		return nil, errors.New("本地应答")
	})}
	for i, args := range [][2]string{{"", ""}, {"\t", "local"}, {"local", "\u3000"}} {
		got, err := New火山翻译(args[0], args[1]).E翻译("hello", "en_US", "zh_CN")
		testcheck.Checkf(t, got == "" && err != nil, "第 %d 组配置得到 %q 和 %v", i, got, err)
	}
}
