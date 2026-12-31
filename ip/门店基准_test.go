package ip

import (
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/httpclient"
)

// Benchmark门店归属 只替换外部请求，计入客户端创建和读取归属信息的过程。
func Benchmark门店归属(b *testing.B) {
	original := queryIP
	defer func() { queryIP = original }()
	for _, tc := range []struct{ name, detail string }{
		{"四项", ""},
		{"带编号", `,"country_id":"CN","region_id":"110000","city_id":"010","isp_id":"100017","ip":"203.0.113.8"`},
		{"带网点", `,"stores":[` + strings.Repeat(`{"name":"书店","code":"000386"},`, 128) + "null]"},
	} {
		raw := `{"code":0,"data":{"country":"示例国","region":"示例省","city":"北店","isp":"示例网络"` + tc.detail + "}}"
		queryIP = func(_ *httpclient.Ehttp, _ string, _ ...any) (string, error) { return raw, nil }
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if got := E获取ip信息("203.0.113.8"); got != "示例国 示例省 北店 示例网络" {
					b.Fatal(got)
				}
			}
		})
	}
}
