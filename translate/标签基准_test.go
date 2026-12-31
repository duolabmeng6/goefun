package translate_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/translatetest"
	"github.com/duolabmeng6/goefun/v2/translate/deepl"
)

// Benchmark双语标签 以本机应答核对请求生成和译文提取。外部平台的耗时不计入。
func Benchmark双语标签(b *testing.B) {
	const title = "青禾书店 · 预约单 000386"
	const label = "Pickup #000386"
	memo := 服务样本{"含备注", deepl.NewDeepL翻译("sample"), "{\"memo\":\"" + strings.Repeat("青禾", 2048) + "\",\"translations\":[{\"text\":%s}]}"}
	for _, row := range append(标签样本集(), memo) {
		b.Run(row.name, func(b *testing.B) {
			reply := fmt.Sprintf(row.format, strconv.Quote(label))
			if row.name == "阿里云网页" {
				reply = strings.Replace(reply, "#", "&#35;", 1)
			}
			stub := &translatetest.Sample{Reply: reply, Token: row.name == "必应"}
			defer translatetest.Use(stub)()
			for b.Loop() {
				stub.Actions = stub.Actions[:0]
				if got, err := row.svc.E翻译(title, "zh_CN", "en_US"); err != nil || got != label {
					b.Fatal(got, err)
				}
			}
		})
	}
}
