package ini_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ini"
)

// Benchmark门店配置 比较命中、继承、首次查询可选项和写回的成本。
func Benchmark门店配置(b *testing.B) {
	const text = "[shop]\ncity=杭州\ncharge=500\n[shop.north]\ncity=北京\n"
	for _, tc := range []struct{ name, section, key, want string }{
		{"读取", "shop", "city", "杭州"}, {"继承", "shop.north", "charge", "500"}, {"缺少键", "shop", "discount", "无"}, {"缺少节", "stock", "book", "无"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			cfg := ini.New配置项(text, true)
			for b.Loop() {
				if got := cfg.E读配置项(tc.section, tc.key, "无"); got != tc.want {
					b.Fatal(got)
				}
			}
		})
	}
	var keys [128]string
	var raw strings.Builder
	raw.WriteString(text)
	raw.WriteString("[products]\n")
	for i := range keys {
		keys[i] = fmt.Sprintf("p%d", i)
		fmt.Fprintf(&raw, "%s=1\n", keys[i])
	}
	for _, action := range []string{"上架", "查询可选项", "枚举可选节", "更新库存"} {
		b.Run(action, func(b *testing.B) {
			initial := text
			if action == "更新库存" {
				initial = raw.String()
			}
			for b.Loop() {
				cfg := ini.New配置项(initial, true)
				for _, name := range keys {
					switch action {
					case "上架", "更新库存":
						if !cfg.E写配置项("products", name, "9") {
							b.Fatal(name)
						}
					case "查询可选项":
						if v := cfg.E读配置项("shop", name, "0"); v != "0" {
							b.Fatal(v)
						}
					case "枚举可选节":
						if v := cfg.E取项名(name); len(v) != 0 {
							b.Fatal(v)
						}
					}
				}
				if action == "上架" || action == "更新库存" {
					if cfg.E读配置项("products", keys[127], "0") != "9" {
						b.Fatal("未写入")
					}
				}
			}
		})
	}
}

// Benchmark收银台读取 每次查三项，交替读取，包含有值和未指定的项。
func Benchmark收银台读取(b *testing.B) {
	const text = "[shop]\ncity=杭州\ncharge=500\n[shop.north]\ncity=北京\n"
	for _, tc := range []struct{ op, section, third, want string }{{"命中", "shop.north", "charge", "500"}, {"混合", "shop", "unpaid", "无"}, {"缺少分店", "shop.west", "city", "杭州"}} {
		b.Run(tc.op, func(b *testing.B) {
			c := ini.New配置项(text, true)
			for b.Loop() {
				if c.E读配置项("shop", "city", "") != "杭州" || c.E读配置项("shop.north", "city", "") != "北京" || c.E读配置项(tc.section, tc.third, "无") != tc.want {
					b.Fatal("错误值")
				}
			}
		})
	}
	for _, count := range []int{64, 1024, 4096} {
		var raw strings.Builder
		raw.WriteString("[stock]\n")
		for i := range count {
			fmt.Fprintf(&raw, "sku%d=0\n", i)
		}
		key := fmt.Sprintf("sku%d", count-1)
		b.Run(fmt.Sprintf("就地更新%d", count), func(b *testing.B) {
			c := ini.New配置项(raw.String(), true)
			for b.Loop() {
				if !c.E写配置项("stock", key, "2") {
					b.Fatal("失败")
				}
			}
			if c.E读配置项("stock", key, "") != "2" {
				b.Fatal("更新未写入")
			}
		})
	}
}
