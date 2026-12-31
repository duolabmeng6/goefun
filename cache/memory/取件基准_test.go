package memory_test

import (
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/cache/memory"
)

// Benchmark取件状态 预先生成书店取件号。分别计时覆盖、读回、未命中、过期删除和重新建表。
func Benchmark取件状态(b *testing.B) {
	for _, n := range []int{1, 256, 65536} {
		keys := make([]string, n)
		for i := range keys {
			keys[i] = "青禾-" + strconv.Itoa(100000+i)
		}
		name := strconv.Itoa(n)
		c := memory.NewMem缓存器()
		for _, k := range keys {
			_ = c.Set(k, "待取", 3600)
		}
		b.Run("覆盖/"+name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				if err := c.Set(keys[i], "待取", 3600); err != nil {
					b.Fatal(err)
				}
				i = (i + 859) & (n - 1)
			}
		})
		b.Run("命中/"+name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				if v, err := c.Get(keys[i]); err != nil || v != "待取" {
					b.Fatal(v, err)
				}
				i = (i + 859) & (n - 1)
			}
		})
		b.Run("交接/"+name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				if err := c.Set(keys[i], "已取", 3600); err != nil {
					b.Fatal(err)
				}
				if v, err := c.Get(keys[i]); err != nil || v != "已取" {
					b.Fatal(v, err)
				}
				i = (i + 859) & (n - 1)
			}
		})
		if n != 256 {
			continue
		}
		b.Run("未命中", func(b *testing.B) {
			for b.Loop() {
				if v, err := c.Get("青禾-999999"); err == nil || v != nil {
					b.Fatal(v, err)
				}
			}
		})
		b.Run("过期", func(b *testing.B) {
			for b.Loop() {
				if err := c.Set("旧单", "撤销", -1); err != nil {
					b.Fatal(err)
				}
				if v, err := c.Get("旧单"); err == nil || v != nil {
					b.Fatal(v, err)
				}
			}
		})
		b.Run("新建256单", func(b *testing.B) {
			for b.Loop() {
				empty := memory.NewMem缓存器()
				for _, k := range keys {
					if err := empty.Set(k, "待取", 3600); err != nil {
						b.Fatal(err)
					}
				}
				if v, err := empty.Get(keys[255]); err != nil || v != "待取" {
					b.Fatal(v, err)
				}
			}
		})
	}
}

// Benchmark共用货架 使用同一缓存模拟多个柜台查件，比较纯读、两种读写比例与纯写。
func Benchmark共用货架(b *testing.B) {
	keys := make([]string, 4096)
	for i := range keys {
		keys[i] = strconv.Itoa(100000 + i)
	}
	for i, name := range []string{"查单", "七读一写", "一读一写", "更新"} {
		interval := []int{-1, 7, 1, 0}[i]
		b.Run(name, func(b *testing.B) {
			c := memory.NewMem缓存器()
			for _, k := range keys {
				_ = c.Set(k, "在架", 3600)
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				i := 0
				for pb.Next() {
					if interval >= 0 && i&interval == 0 {
						if err := c.Set(keys[i], "在架", 3600); err != nil {
							b.Error(err)
						}
					} else if v, err := c.Get(keys[i]); err != nil || v != "在架" {
						b.Error(v, err)
					}
					i = (i + 859) & (len(keys) - 1)
				}
			})
		})
	}
}
