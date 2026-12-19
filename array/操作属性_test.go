package array_test

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v3/array"
)

// Test稳定去重属性 穷举长度不超过七的三值序列，首现位置决定去重顺序，也决定移除哪一个副本。
func Test稳定去重属性(t *testing.T) {
	alphabet := []string{"", "甲", "乙"}
	for n, count := 0, 1; n <= 7; n, count = n+1, count*len(alphabet) {
		for code := 0; code < count; code++ {
			input := make([]string, n)
			k := code
			first := map[string]int{}
			want := []string{}
			for i := range input {
				x := alphabet[k%len(alphabet)]
				k /= len(alphabet)
				input[i] = x
				if _, ok := first[x]; !ok {
					first[x] = i
					want = append(want, x)
				}
			}
			for _, safe := range []bool{false, true} {
				src := array.NewStrArrayFromCopy(input, safe)
				if got := src.Clone().Unique().Unique().Slice(); !reflect.DeepEqual(got, want) {
					t.Fatalf("去重 %q 得到 %q，期望 %q", input, got, want)
				}
				for _, x := range alphabet {
					a := src.Clone()
					i, found := first[x]
					if !found {
						i = -1
					}
					if a.Search(x) != i || a.Contains(x) != found || a.RemoveValue(x) != found {
						t.Fatalf("查找或移除 %q 失败 %q", x, input)
					}
					expected := append([]string{}, input...)
					if found {
						expected = append(expected[:i], expected[i+1:]...)
					}
					if !reflect.DeepEqual(a.Slice(), expected) {
						t.Fatalf("移除 %q 后得到 %q，期望 %q", x, a, expected)
					}
				}
				clone := src.Clone()
				if n > 0 {
					clone.Slice()[0] = "改变"
					if (clone.Get(0) == "改变") == safe || src.Get(0) != input[0] {
						t.Fatal("克隆共享元素或锁设置丢失")
					}
				}
				sorted := append([]string{}, input...)
				sort.Strings(sorted)
				clone = src.Clone()
				clone.E数组排序(true)
				for i, x := range clone.Slice() {
					if x != sorted[n-1-i] {
						t.Fatalf("降序错误 %q", clone)
					}
				}
				if !reflect.DeepEqual(src.Slice(), input) {
					t.Fatal("原始数组被修改")
				}
			}
		}
	}
}

// Test视图隔离属性 检查安全数组返回的视图及其可追加容量均无法覆盖内部元素。
func Test视图隔离属性(t *testing.T) {
	for n := 1; n <= 24; n++ {
		values := make([]string, n, n+16)
		for i := range values {
			values[i] = fmt.Sprint(i)
		}
		for k := 0; k <= n; k++ {
			a := array.NewStrArrayFromCopy(values, true)
			for _, view := range [][]string{a.Slice(), a.Range(0, k), a.SubSlice(0, k)} {
				if len(view) > 0 {
					view[0] = "修改"
				}
				_ = append(view, "扩容")
			}
			for _, part := range a.Chunk(k + 1) {
				part[0] = "修改"
				_ = append(part, "扩容")
			}
			if !reflect.DeepEqual(values, a.Slice()) {
				t.Fatal("只读视图泄露内部存储")
			}
			left := a.PopLefts(k)
			if !reflect.DeepEqual(left, values[:k]) {
				t.Fatalf("左取 %d 得到 %v", k, left)
			}
			_ = append(left, "扩容")
			if !reflect.DeepEqual(a.Slice(), values[k:]) {
				t.Fatalf("向左取的切片追加修改了剩余数组，n=%d k=%d", n, k)
			}
			b := array.NewStrArrayFromCopy(values, true)
			right := b.PopRights(k)
			b.Append("再追加")
			if !reflect.DeepEqual(right, values[n-k:]) {
				t.Fatal("后续写入覆盖已取出的尾部")
			}
		}
	}
}

// Test数组编辑属性 验证不同预留容量的插入删除往返、分组拼接，以及机器整数极值。
func Test数组编辑属性(t *testing.T) {
	for n := 0; n <= 32; n++ {
		for _, spare := range []int{0, 1, 8} {
			for i := 0; i <= n; i++ {
				values := make([]string, n, n+spare)
				for j := range values {
					values[j] = fmt.Sprint(j)
				}
				before := append([]string{}, values...)
				a := array.NewStrArrayFrom(values, true)
				a.InsertBefore(i, "新增")
				if a.Remove(i) != "新增" || !reflect.DeepEqual(a.Slice(), before) {
					t.Fatalf("插入删除未还原 %d/%d", i, n)
				}
				for _, k := range []int{math.MinInt, -1, 0, 1, n, n + 1, math.MaxInt} {
					chunks := a.Chunk(k)
					if k <= 0 {
						if chunks != nil {
							t.Fatal("非正分块应为空")
						}
						continue
					}
					flat := []string{}
					for j, chunk := range chunks {
						if len(chunk) == 0 || len(chunk) > k || j < len(chunks)-1 && len(chunk) != k {
							t.Fatal("分块长度异常")
						}
						flat = append(flat, chunk...)
					}
					if !reflect.DeepEqual(flat, before) {
						t.Fatal("分组再连接发生变化")
					}
				}
				if len(a.PopLefts(-1)) != 0 || len(a.PopRights(math.MinInt)) != 0 || !reflect.DeepEqual(a.Pad(math.MinInt, "填").Slice(), before) {
					t.Fatal("不可表示的请求应不修改数组")
				}
				a.Fill(math.MaxInt, 2, "填")
				if a.Join(",") != strings.Join(append(before, "填", "填"), ",") {
					t.Fatal("起点溢出导致追加丢失")
				}
			}
		}
	}
}

// Test数组解码事务属性 验证两种入口在混合类型输入出错时保留原有元素。
func Test数组解码事务属性(t *testing.T) {
	for i := 0; i < 20; i++ {
		data := []byte("[" + strings.Repeat(`"替换",`, i) + "42]")
		for _, raw := range []bool{false, true} {
			var a array.StrArray
			a.Append("原值", "保留")
			var err error
			if raw {
				err = a.UnmarshalJSON(data)
			} else {
				err = a.UnmarshalValue(data)
			}
			if err == nil || a.Join("") != "原值保留" {
				t.Fatalf("失败时部分写入 %s", data)
			}
		}
	}
}
