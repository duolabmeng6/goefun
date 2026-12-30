package jsondata_test

import (
	"fmt"
	"testing"

	"github.com/duolabmeng6/goefun/v2/jsondata"
)

// Benchmark查询订单 对照单个字段、通配查询和缺失路径，校验每次查询结果。
func Benchmark查询订单(b *testing.B) {
	lines := make([]any, 256)
	for i := range lines {
		lines[i] = map[string]any{"编号": fmt.Sprintf("%04d", i), "数量": i, "签收": i%2 == 0, "快递.单~号": "0386", "备注": nil}
	}
	lines[0].(map[string]any)["取消"] = true
	lines[255].(map[string]any)["附言"] = "晚点取"
	groups := jsondata.Wrap([]any{lines, []any{}, nil, lines})
	v := jsondata.Wrap(map[string]any{"今日": map[string]any{"明细": lines, "": true}})
	for _, tc := range []struct {
		name string
		ok   func() bool
	}{
		{"取文本", func() bool { return v.GetString("今日.明细.127.编号") == "0127" }},
		{"整数", func() bool { return v.GetInt("今日.明细.128.数量") == 128 }},
		{"布尔", func() bool { return v.GetBool("今日.明细.254.签收") }},
		{"空键", func() bool { return v.GetBool("今日.") }},
		{"转义", func() bool { return v.GetString("今日.明细.0.快递~1单~0号") == "0386" }},
		{"空值存在", func() bool { return v.ExistsP("今日.明细.11.备注") }},
		{"缺少键", func() bool { return !v.ExistsP("今日.明细.22.未知") }},
		{"下标越界", func() bool { return v.Path("今日.明细.999.数量") == nil }},
		{"分段查询", func() bool { return v.Search("今日", "明细", "3", "数量").Data() == 3 }},
		{"指针", func() bool {
			got, err := v.JSONPointer("/今日/明细/7/编号")
			return err == nil && got.Data() == "0007"
		}},
		{"数组长度", func() bool { return v.GetArrayCount("今日.明细") == len(lines) }},
		{"所有行", func() bool { return v.GetArrayCount("今日.明细.*") == len(lines) }},
		{"所有编号", func() bool {
			items, _ := v.Path("今日.明细.*.编号").Data().([]any)
			return len(items) == len(lines) && items[0] == "0000" && items[255] == "0255"
		}},
		{"多层", func() bool {
			out, _ := groups.Path("*.*.编号").Data().([]any)
			return len(out) == 2 && len(out[0].([]any)) == len(lines)
		}},
		{"仅首行命中", func() bool {
			out, _ := v.Path("今日.明细.*.取消").Data().([]any)
			return len(out) == 1 && out[0] == true
		}},
		{"仅最后命中", func() bool {
			out, _ := v.Path("今日.明细.*.附言").Data().([]any)
			return len(out) == 1 && out[0] == "晚点取"
		}},
		{"全部缺少", func() bool { return !v.ExistsP("今日.明细.*.未定义") }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if !tc.ok() {
					b.Fatal("查询结果不符合预期")
				}
			}
		})
	}
}
