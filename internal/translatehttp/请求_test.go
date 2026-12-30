package translatehttp

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// Test默认翻译客户端 默认工厂每次创建相互独立的 HTTP 客户端。
func Test默认翻译客户端(t *testing.T) {
	a, b := NewClient(), NewClient()
	testcheck.Requiref(t, a != b, "重复使用同一客户端")
	if _, ok := a.(*httpclient.Ehttp); !ok {
		t.Fatal("生产工厂未使用 httpclient")
	}
}
