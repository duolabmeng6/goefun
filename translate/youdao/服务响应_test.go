package youdao

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
)

// Test有道翻译_E翻译 核对有道翻译的请求方法、样本文本、译文提取和请求错误。
func Test有道翻译_E翻译(t *testing.T) {
	sample := &translatetest.Sample{Reply: `{"translation":"你好"}`}
	defer translatetest.Use(sample)()
	service := New有道翻译("demo", "sample")
	result, err := service.E翻译("hello", "en_US", "zh_CN")
	testcheck.Checkf(t, err == nil && result == "你好", "译文 %q，错误 %v", result, err)
	if strings.Join(sample.Actions, " ") != "POST" || !strings.Contains(sample.Request, "hello") {
		t.Error("请求方法或传入文本不符合约定")
	}
	sample.Fail = true
	if result, err = service.E翻译("hello", "en_US", "zh_CN"); err == nil || result != "" {
		t.Error("模拟失败时应返回空译文和错误")
	}
}

// Test有道翻译_签名输入 按既有接口约定核对字节长度边界与标准摘要的十六进制表示。
func Test有道翻译_签名输入(t *testing.T) {
	svc := New有道翻译("", "")
	for _, tc := range []struct{ input, want string }{
		{"12345678901234567890", "12345678901234567890"},
		{"1234567890abc1234567890", "1234567890231234567890"},
	} {
		if got := svc.Truncate(tc.input); got != tc.want {
			t.Errorf("输入 %q 得到 %q，期望 %q", tc.input, got, tc.want)
		}
	}
	sum := sha256.Sum256([]byte("sample"))
	if got := svc.Encrypt("sample"); got != hex.EncodeToString(sum[:]) {
		t.Error("与标准库摘要不一致")
	}
}
