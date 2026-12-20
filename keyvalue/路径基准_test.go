package keyvalue_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/keyvalue"
)

// Benchmark点路径 逐次验证订单属性读取，区分单段、转义、数组、未命中及加载成本。
func Benchmark点路径(b *testing.B) {
	const order = `{"总数":28,"收件人":{"地址":{"城市":"杭州"},"名称.别名":"青荷","自提":true},"清单":[{"货号":"A","件数":18},{"货号":"B","件数":10}]}`
	v := keyvalue.NewJson()
	if v.LoadFromJsonString(order) {
		b.Fatal("无法加载样本")
	}
	for _, tc := range []struct {
		name  string
		valid func() bool
	}{
		{"单段", func() bool { return v.GetInt("总数") == 28 }},
		{"多段", func() bool { return v.E取文本("收件人.地址.城市") == "杭州" }},
		{"下标", func() bool { return v.E取值("清单.1.件数") == 10 }},
		{"转义", func() bool { return v.GetString("收件人.名称~1别名") == "青荷" }},
		{"逻辑", func() bool { return v.E取逻辑值("收件人.自提") }},
		{"缺键", func() bool { return v.GetString("收件人.称谓") == "" }},
		{"通配", func() bool { return v.GetString("清单.*.货号") == `["A","B"]` }},
		{"缺段", func() bool { return !v.GetBool("收件人.单位.自提") }},
		{"容器", func() bool { return v.Json.GetString("收件人.地址.城市") == "杭州" }},
		{"容器缺键", func() bool { return v.Json.Path("收件人.称谓") == nil }},
		{"指针", func() bool {
			n, err := v.Json.JSONPointer("/清单/0/货号")
			return err == nil && n.Data() == "A"
		}},
		{"载入再读", func() bool {
			n := keyvalue.NewJson()
			return !n.LoadFromJsonString(order) && n.GetInt("总数") == 28
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if !tc.valid() {
					b.Fatal("读取结果不符")
				}
			}
		})
	}
}
