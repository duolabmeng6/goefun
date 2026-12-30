package array_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
)

// Benchmark重开清单 读取保存的编号、中文、转义或带缩进清单，核对还原内容。
func Benchmark重开清单(b *testing.B) {
	for _, n := range []int{1, 16, 4096} {
		for _, form := range []string{"编号", "中文", "转义", "末尾转义", "缩进", "长文本", "混合空"} {
			values := make([]string, n)
			for i := range values {
				s := fmt.Sprintf("%06d", i+386)
				switch form {
				case "中文":
					s = "青禾/一号店/订单" + s
				case "转义":
					s += "\t\n"
				case "末尾转义":
					if i == n-1 {
						s += "\""
					}
				case "长文本":
					s += strings.Repeat("abc_0123", 32)
				case "混合空":
					if i%2 == 0 {
						s = ""
					}
				}
				values[i] = s
			}
			var raw []byte
			var err error
			if form == "缩进" {
				raw, err = json.MarshalIndent(values, "", "  ")
			} else {
				raw, err = json.Marshal(values)
			}
			if err != nil {
				b.Fatal(err)
			}
			b.Run(strconv.Itoa(n)+"/"+form, func(b *testing.B) {
				var a array.StrArray
				for b.Loop() {
					if err := a.UnmarshalJSON(raw); err != nil {
						b.Fatal(err)
					}
				}
				if !slices.Equal(a.Array, values) {
					b.Fatal("结果不符")
				}
			})
		}
	}
}
