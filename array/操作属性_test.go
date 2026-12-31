package array_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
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
					testcheck.Requiref(t, (clone.Get(0) == "改变") != safe && src.Get(0) == input[0], "克隆共享元素或锁设置丢失")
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
				testcheck.Requiref(t, reflect.DeepEqual(src.Slice(), input), "原始数组被修改")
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
			testcheck.Requiref(t, reflect.DeepEqual(values, a.Slice()), "只读视图泄露内部存储")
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
			testcheck.Requiref(t, reflect.DeepEqual(right, values[n-k:]), "后续写入覆盖已取出的尾部")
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
						testcheck.Requiref(t, chunks == nil, "非正分块应为空")
						continue
					}
					flat := []string{}
					for j, chunk := range chunks {
						testcheck.Requiref(t, len(chunk) != 0 && len(chunk) <= k && (j >= len(chunks)-1 || len(chunk) == k), "分块长度异常")
						flat = append(flat, chunk...)
					}
					testcheck.Requiref(t, reflect.DeepEqual(flat, before), "分组再连接发生变化")
				}
				if len(a.PopLefts(-1)) != 0 || len(a.PopRights(math.MinInt)) != 0 || !reflect.DeepEqual(a.Pad(math.MinInt, "填").Slice(), before) {
					t.Fatal("不可表示的请求应不修改数组")
				}
				a.Fill(math.MaxInt, 2, "填")
				testcheck.Requiref(t, a.Join(",") == strings.Join(append(before, "填", "填"), ","), "起点溢出导致追加丢失")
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
			testcheck.Requiref(t, err != nil && a.Join("") == "原值保留", "失败时部分写入 %s", data)
		}
	}
}

// Test分组追加隔离 逐组补满预留容量再多追加一项，检查其他组、尾组和原数组不变。
func Test分组追加隔离(t *testing.T) {
	for _, size := range []int{1, 3, 5, 7, 16, 31, 32, 33, 257} {
		data := make([]string, 1025)
		for i := range data {
			data[i] = fmt.Sprint(i)
		}
		a := array.NewStrArrayFromCopy(data, true)
		for i, part := range a.Chunk(size) {
			want := a.Range(i*size, (i+1)*size)
			if cap(part) != cap(want) || !slices.Equal(part, want) {
				t.Fatalf("每组 %d 项的第 %d 组内容或容量不符", size, i)
			}
			part = part[:cap(part)]
			for j := range part {
				part[j] = "改"
			}
			_ = append(part, "新")
		}
		testcheck.Requiref(t, slices.Equal(data, a.Array), "每组 %d 项时改动了原数组", size)
	}
}

// Test填充跨容量 按逐项追加的结果核对原数组、预留空间和新切片容量。
func Test填充跨容量(t *testing.T) {
	for _, pair := range [][2]string{{"", "替"}, {"原", ""}} {
		old, value := pair[0], pair[1]
		for _, start := range []int{math.MinInt, -1, 0, 1, 5, math.MaxInt} {
			for _, count := range []int{-1, 0, 1, 4, 6, 7, 8, 9, 14, 15, 128} {
				src := slices.Repeat([]string{old}, 7)
				initial := slices.Clip(slices.Clone(src))
				a := array.NewStrArrayFrom(src[:3])
				a.Fill(start, count, value)
				want := initial[:3]
				first := min(max(0, start), len(want))
				for i := first; i < first+count; i++ {
					if i < len(want) {
						want[i] = value
					} else {
						want = append(want, value)
					}
				}
				if cap(a.Array) != cap(want) || !slices.Equal(a.Array, want) || !slices.Equal(src, initial) {
					t.Fatalf("起点 %d 数量 %d 得到 %q，预留区 %q", start, count, a.Array, src)
				}
			}
		}
	}
}

// Test左补独立 检查补齐后的写入不覆盖原数组中的元素及预留空间。
func Test左补独立(t *testing.T) {
	for n := range 17 {
		for _, spare := range []int{0, 1, 32} {
			for _, k := range []int{1, n + 1, 32} {
				src := slices.Repeat([]string{"存"}, n+spare)
				a := array.NewStrArrayFrom(src[:n])
				a.Pad(-n-k, "新")
				want := append(slices.Repeat([]string{"新"}, k), src[:n]...)
				if cap(a.Array) != cap(want) || !slices.Equal(a.Array, want) {
					t.Fatalf("左补 %d 项，原长 %d，预留 %d", k, n, spare)
				}
				clear(a.Array)
				if slices.Contains(src, "") {
					t.Fatal("左补与原切片共用存储")
				}
			}
		}
	}
}

// Test补空覆盖预留区 检查已有内容的预留区只有本次扩展的部分被清空。
func Test补空覆盖预留区(t *testing.T) {
	src := slices.Repeat([]string{"存"}, 18)
	a := array.NewStrArrayFrom(src[:1]).Pad(17, "")
	testcheck.DeepEqual(t, a.Array, append([]string{"存"}, make([]string, 16)...))
	testcheck.Equal(t, src[17], "存")
}

// Fuzz重开清单 对照 encoding/json，检查错误、切片容量、输入独立性和失败时的原值。
func Fuzz重开清单(f *testing.F) {
	for _, s := range []string{
		"", "[]", "null", `[""]`, `["订单","000386","😀",""]`, `["\u4e00","b"]`, `["a","b\n"]`,
		`["","",",","","a,b",""]`, `["a",null,""]`, `["a",","b"]`, `["中","a","b","后"]`,
		`["\",""]`, `["a","b",0]`, `["a" "b"]`, `["a", "b"]`, `["甲","乙"`,
		"[\"\xff\"]", "[\"1234567\x1f\"]", "[\"甲\r乙\"]", `["A` + strings.Repeat(`","12345678`, 1024) + `"]`,
		`["1234","` + strings.Repeat("x", 4097) + `","","001"]`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(checkList)
}

// Test重开跨容量 并发重开长短清单，对照标准库的内容、容量和独立性。
func Test重开跨容量(t *testing.T) {
	for _, n := range []int{1, 3, 7, 8, 9, 255, 256, 257, 1023, 1024, 1025, 8193, 16385} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			checkList(t, []byte(`["首"`+strings.Repeat(`,"件"`, n-1)+`]`))
		})
	}
}

// checkList 对照新切片的解码，输入被修改后也须保持独立。
func checkList(t *testing.T, raw []byte) {
	t.Helper()
	data := slices.Clone(raw)
	var want []string
	expected := json.Unmarshal(raw, &want)
	src := []string{"原值", "未读"}
	a := array.NewStrArrayFrom(src[:1], true)
	got := a.UnmarshalJSON(data)
	if !reflect.DeepEqual(got, expected) || !slices.Equal(data, raw) || !slices.Equal(src, []string{"原值", "未读"}) {
		t.Fatalf("输入 %q，错误 %#v，期望 %#v，原切片 %q", raw, got, expected, src)
	}
	clear(data)
	if got != nil {
		testcheck.Requiref(t, len(a.Array) == 1 && cap(a.Array) == 2 && &a.Array[0] == &src[0], "失败时原切片被替换")
		return
	}
	if !reflect.DeepEqual(a.Array, want) || cap(a.Array) != cap(want) {
		t.Fatalf("输入 %q，得到 %#v 容量 %d，期望 %#v 容量 %d", raw, a.Array, cap(a.Array), want, cap(want))
	}
}
