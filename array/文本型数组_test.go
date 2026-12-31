package array_test

import (
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/array"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestNewStrArray 检查新数组没有元素。
func TestNewStrArray(t *testing.T) {
	testcheck.Equal(t, array.NewStrArray(true).Len(), 0)
}

// TestNewStrArraySize 核对初始长度、容量和零值。
func TestNewStrArraySize(t *testing.T) {
	a := array.NewStrArraySize(2, 5)
	if a.Len() != 2 || cap(a.Array) != 5 || a.Get(0) != "" {
		t.Fatalf("初始值 %#v，容量 %d", a.Array, cap(a.Array))
	}
}

// TestNewStrArrayFrom 核对数组与输入切片的存储关系。
func TestNewStrArrayFrom(t *testing.T) {
	原始 := []string{"旧"}
	a := array.NewStrArrayFrom(原始)
	原始[0] = "新"
	testcheck.Equal(t, a.Get(0), "新")
}

// TestNewStrArrayFromCopy 核对数组与输入切片的存储关系。
func TestNewStrArrayFromCopy(t *testing.T) {
	原始 := []string{"旧"}
	a := array.NewStrArrayFromCopy(原始)
	原始[0] = "新"
	testcheck.Equal(t, a.Get(0), "旧")
}

// TestNew文本型数组 检查默认启用锁时切片副本不会改写原数组。
func TestNew文本型数组(t *testing.T) {
	a := array.New文本型数组().Append("甲")
	s := a.Slice()
	s[0] = "乙"
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_Set 验证首个元素可替换。
func TestStrArray_Set(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Set(0, "新")
	testcheck.Equal(t, a.Join(""), "新")
}

// TestStrArray_SetArray 验证传入 nil 会移除旧成员。
func TestStrArray_SetArray(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.SetArray(nil)
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_Replace 验证过长输入不会扩充数组。
func TestStrArray_Replace(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Replace([]string{"乙", "丙"})
	testcheck.Equal(t, a.Join(""), "乙")
}

// TestStrArray_Sort 验证默认升序排列。
func TestStrArray_Sort(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"b", "a", "c"})
	a.Sort()
	testcheck.Equal(t, a.Join(""), "abc")
}

// TestStrArray_SortFunc 验证按字节长度的自定义排序。
func TestStrArray_SortFunc(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "a"})
	a.SortFunc(func(x, y string) bool { return len(x) < len(y) })
	testcheck.Equal(t, a.Join(""), "a甲")
}

// TestStrArray_InsertBefore 验证在末尾位置插入。
func TestStrArray_InsertBefore(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.InsertBefore(1, "乙")
	testcheck.Equal(t, a.Join(""), "甲乙")
}

// TestStrArray_InsertAfter 验证在最后一项后插入。
func TestStrArray_InsertAfter(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.InsertAfter(0, "乙")
	testcheck.Equal(t, a.Join(""), "甲乙")
}

// TestStrArray_PushLeft 验证对空数组头插。
func TestStrArray_PushLeft(t *testing.T) {
	a := array.NewStrArray()
	a.PushLeft("甲")
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_PushRight 验证对空数组尾插。
func TestStrArray_PushRight(t *testing.T) {
	a := array.NewStrArray()
	a.PushRight("甲")
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_Append 验证没有参数时保留原值。
func TestStrArray_Append(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Append()
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_Clear 验证所有成员都被移除。
func TestStrArray_Clear(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Clear()
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_Unique 验证相邻两项去重。
func TestStrArray_Unique(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"a", "a", "b"})
	a.Unique()
	testcheck.Equal(t, a.Join(""), "ab")
}

// TestStrArray_Fill 验证负起点从首项开始。
func TestStrArray_Fill(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Fill(-1, 1, "替")
	testcheck.Equal(t, a.Join(""), "替乙")
}

// TestStrArray_Pad 核对两侧补足、保持已有长度以及链式调用的接收者。
func TestStrArray_Pad(t *testing.T) {
	for _, tc := range []struct {
		size int
		want string
	}{
		{-4, "〇〇甲乙"}, {-2, "甲乙"}, {-1, "甲乙"}, {0, "甲乙"}, {1, "甲乙"}, {2, "甲乙"}, {4, "甲乙〇〇"},
	} {
		a := array.NewStrArrayFrom([]string{"甲", "乙"})
		if result := a.Pad(tc.size, "〇"); result != a {
			t.Errorf("长度 %d 未返回原数组", tc.size)
		}
		testcheck.Equalf(t, a.Join(""), tc.want, "长度 %d", tc.size)
	}
}

// TestStrArray_Reverse 验证偶数个元素的翻转。
func TestStrArray_Reverse(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Reverse()
	testcheck.Equal(t, a.Join(""), "乙甲")
}

// TestStrArray_E加入成员 验证加入第一个成员。
func TestStrArray_E加入成员(t *testing.T) {
	a := array.NewStrArray()
	a.E加入成员("首")
	testcheck.Equal(t, a.Join(""), "首")
}

// TestStrArray_E删除成员 验证负下标不会删除成员。
func TestStrArray_E删除成员(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.E删除成员(-1)
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_E清除数组 验证清空后可以重新使用。
func TestStrArray_E清除数组(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.E清除数组()
	testcheck.Equal(t, a.Join(""), "")
	a.E加入成员("新")
	testcheck.Equal(t, a.Join(""), "新")
}

// TestStrArray_E数组排序 验证传 true 时按降序排列。
func TestStrArray_E数组排序(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"a", "b", "c"})
	a.E数组排序(true)
	testcheck.Equal(t, a.Join(""), "cba")
}

// TestStrArray_E插入成员 验证在长度处插入等同于追加。
func TestStrArray_E插入成员(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.E插入成员(1, "乙")
	testcheck.Equal(t, a.Join(""), "甲乙")
}

// TestStrArray_Get 验证按下标读取成员。
func TestStrArray_Get(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.Equal(t, a.Get(0), "甲")
}

// TestStrArray_Sum 验证空数组上的返回值。
func TestStrArray_Sum(t *testing.T) {
	a := array.NewStrArray()
	testcheck.Equal(t, a.Sum(), 0)
}

// TestStrArray_Len 验证空数组上的返回值。
func TestStrArray_Len(t *testing.T) {
	a := array.NewStrArray()
	testcheck.Equal(t, a.Len(), 0)
}

// TestStrArray_Contains 验证未找到成员时的结果。
func TestStrArray_Contains(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.Equal(t, a.Contains("缺"), false)
}

// TestStrArray_Search 验证未找到成员时的结果。
func TestStrArray_Search(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.Equal(t, a.Search("乙"), -1)
}

// TestStrArray_Join 验证空数组上的返回值。
func TestStrArray_Join(t *testing.T) {
	a := array.NewStrArray()
	testcheck.Equal(t, a.Join(","), "")
}

// TestStrArray_String 验证空数组上的返回值。
func TestStrArray_String(t *testing.T) {
	a := array.NewStrArray()
	testcheck.Equal(t, a.String(), "[]")
}

// TestStrArray_E取数组成员数 验证空数组上的返回值。
func TestStrArray_E取数组成员数(t *testing.T) {
	a := array.NewStrArray()
	testcheck.Equal(t, a.E取数组成员数(), 0)
}

// TestStrArray_E取值 验证按下标读取成员。
func TestStrArray_E取值(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	testcheck.Equal(t, a.E取值(1), "乙")
}

// TestStrArray_Remove 同时核对返回值和剩余成员。
func TestStrArray_Remove(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.DeepEqual(t, a.Remove(2), "")
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_RemoveValue 同时核对返回值和剩余成员。
func TestStrArray_RemoveValue(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "甲"})
	testcheck.DeepEqual(t, a.RemoveValue("甲"), true)
	testcheck.Equal(t, a.Join(""), "甲")
}

// TestStrArray_PopLeft 同时核对返回值和剩余成员。
func TestStrArray_PopLeft(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.DeepEqual(t, a.PopLeft(), "甲")
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_PopRight 同时核对返回值和剩余成员。
func TestStrArray_PopRight(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.DeepEqual(t, a.PopRight(), "甲")
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_PopLefts 同时核对返回值和剩余成员。
func TestStrArray_PopLefts(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.DeepEqual(t, a.PopLefts(3), []string{"甲"})
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_PopRights 同时核对返回值和剩余成员。
func TestStrArray_PopRights(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.DeepEqual(t, a.PopRights(3), []string{"甲"})
	testcheck.Equal(t, a.Join(""), "")
}

// TestStrArray_Range 验证区间裁剪。
func TestStrArray_Range(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	testcheck.DeepEqual(t, a.Range(-1, 9), []string{"甲", "乙", "丙"})
}

// TestStrArray_SubSlice 验证负长度向前取值。
func TestStrArray_SubSlice(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	testcheck.DeepEqual(t, a.SubSlice(2, -1), []string{"乙"})
}

// TestStrArray_Chunk 核对残组、非法长度、空输入以及分组和原数组共享的元素。
func TestStrArray_Chunk(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	for _, tc := range []struct {
		size int
		want [][]string
	}{
		{-1, nil}, {0, nil}, {2, [][]string{{"甲", "乙"}, {"丙"}}}, {4, [][]string{{"甲", "乙", "丙"}}},
	} {
		if got := a.Chunk(tc.size); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("每组 %d 项得到 %#v，期望 %#v", tc.size, got, tc.want)
		}
	}
	if got := array.NewStrArray().Chunk(2); got != nil {
		t.Errorf("空输入分组为 %#v", got)
	}
	a.Chunk(2)[1][0] = "丁"
	testcheck.Equalf(t, a.Get(2), "丁", "修改分组后原数组末项")
}

// TestStrArray_Interfaces 验证接口切片中保存字符串。
func TestStrArray_Interfaces(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	testcheck.DeepEqual(t, a.Interfaces(), []interface{}{"甲", "乙", "丙"})
}

// TestStrArray_CountValues 验证每个不同成员的计数。
func TestStrArray_CountValues(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	testcheck.DeepEqual(t, a.CountValues(), map[string]int{"甲": 1, "乙": 1, "丙": 1})
}

// TestStrArray_Slice 检查底层存储是否独立。
func TestStrArray_Slice(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	s := a.Slice()
	s[0] = "乙"
	testcheck.Equal(t, a.Join(""), "乙")
}

// TestStrArray_Clone 检查底层存储是否独立。
func TestStrArray_Clone(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	b := a.Clone()
	a.Set(0, "乙")
	testcheck.Equal(t, b.Get(0), "甲")
}

// TestStrArray_PopRand 通过成员集合或数量验证随机操作。
func TestStrArray_PopRand(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.Equal(t, a.PopRand(), "甲")
	testcheck.Equal(t, a.Len(), 0)
}

// TestStrArray_Rand 通过成员集合或数量验证随机操作。
func TestStrArray_Rand(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲"})
	testcheck.Equal(t, a.Rand(), "甲")
	testcheck.Equal(t, a.Len(), 1)
}

// TestStrArray_PopRands 通过成员集合或数量验证随机操作。
func TestStrArray_PopRands(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"a", "b"})
	items := a.PopRands(5)
	sort.Strings(items)
	testcheck.DeepEqual(t, items, []string{"a", "b"})
	testcheck.Equal(t, a.Len(), 0)
}

// TestStrArray_Rands 通过成员集合或数量验证随机操作。
func TestStrArray_Rands(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"a", "b"})
	items := a.Rands(5)
	sort.Strings(items)
	testcheck.DeepEqual(t, items, []string{"a", "b"})
	testcheck.Equal(t, a.Len(), 2)
}

// TestStrArray_Shuffle 通过成员集合或数量验证随机操作。
func TestStrArray_Shuffle(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "甲"})
	a.Shuffle()
	testcheck.DeepEqual(t, a.CountValues(), map[string]int{"甲": 2, "乙": 1})
}

// TestStrArray_Iterator 验证首次回调返回 false 后立即停止。
func TestStrArray_Iterator(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.Iterator(func(i int, s string) bool { got = append(got, i); return false })
	testcheck.DeepEqual(t, got, []int{0})
}

// TestStrArray_IteratorAsc 验证首次回调返回 false 后立即停止。
func TestStrArray_IteratorAsc(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.IteratorAsc(func(i int, s string) bool { got = append(got, i); return false })
	testcheck.DeepEqual(t, got, []int{0})
}

// TestStrArray_IteratorDesc 验证首次回调返回 false 后立即停止。
func TestStrArray_IteratorDesc(t *testing.T) {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.IteratorDesc(func(i int, s string) bool { got = append(got, i); return false })
	testcheck.DeepEqual(t, got, []int{2})
}

// TestStrArray_LockFunc 验证回调修改作用于底层切片。
func TestStrArray_LockFunc(t *testing.T) {
	a := array.NewStrArray(true).Append("甲", "乙")
	a.LockFunc(func(s []string) { s[1] = "新" })
	testcheck.Equal(t, a.Join(""), "甲新")
}

// TestStrArray_RLockFunc 验证回调收到完整切片。
func TestStrArray_RLockFunc(t *testing.T) {
	a := array.NewStrArray(true).Append("甲", "乙")
	var seen string
	a.RLockFunc(func(s []string) { seen = strings.Join(s, "-") })
	testcheck.Equal(t, seen, "甲-乙")
}

// TestStrArray_MarshalJSON 检查双引号在 JSON 中被转义。
func TestStrArray_MarshalJSON(t *testing.T) {
	a := array.NewStrArray().Append(`a"b`)
	data, err := a.MarshalJSON()
	testcheck.Requiref(t, err == nil && string(data) == `["a\"b"]`, "编码 %s，错误 %v", data, err)
}

// TestStrArray_UnmarshalJSON 验证零值接收者及无效 JSON 的错误反馈。
func TestStrArray_UnmarshalJSON(t *testing.T) {
	var a array.StrArray
	testcheck.NoError(t, a.UnmarshalJSON([]byte(`["甲"]`)))
	testcheck.Equal(t, a.Join(""), "甲")
	testcheck.Requiref(t, a.UnmarshalJSON([]byte("[")) != nil, "无效 JSON 未返回错误")
}

// TestStrArray_UnmarshalValue 验证零值接收者及无效 JSON 的错误反馈。
func TestStrArray_UnmarshalValue(t *testing.T) {
	var a array.StrArray
	testcheck.NoError(t, a.UnmarshalValue([]byte(`["甲"]`)))
	testcheck.Equal(t, a.Join(""), "甲")
	testcheck.Requiref(t, a.UnmarshalValue([]byte("[")) != nil, "无效 JSON 未返回错误")
}

type parcelCode string

// String 给具名元素加上标签，验证导入时保留格式化规则。
func (c parcelCode) String() string { return "编号" + string(c) }

// Test清单导入 核对空值、别名、具名类型与订单号前导零，转换后的清单应独立存储。
func Test清单导入(t *testing.T) {
	type list []string
	var a array.StrArray
	named := list{"003", "甲", "尾"}
	b := [][]byte{{'0', '7'}, nil, {0, 255}}
	full := strings.Repeat("甲", 341) + "0"
	long := full + "末"
	tiny := "-0." + strings.Repeat("0", 323) + "5"
	for _, tc := range []struct {
		input any
		want  []string
	}{
		{nil, nil},
		{[]string(nil), []string{}},
		{[]any(nil), []string{}},
		{[]int(nil), []string{}},
		{[]string(named[:2]), []string{"003", "甲"}},
		{named[:2], []string{"003", "甲"}},
		{[2]string{"003", "甲"}, []string{"003", "甲"}},
		{[]parcelCode{"003"}, []string{"编号003"}},
		{[]any{nil, "003", parcelCode("07"), true}, []string{"", "003", "编号07", "true"}},
		{[]int{3, -4}, []string{"3", "-4"}},
		{[]int{0, 99, 100, -1}, []string{"0", "99", "100", "-1"}},
		{[]int64{math.MinInt64, math.MaxInt64}, []string{"-9223372036854775808", "9223372036854775807"}},
		{[]float64{-math.SmallestNonzeroFloat64, math.Copysign(0, -1), math.NaN(), math.Inf(1)}, []string{tiny, "-0", "NaN", "+Inf"}},
		{[][]byte{[]byte(full), []byte(full), []byte(full), []byte(full), []byte("下批")}, []string{full, full, full, full, "下批"}},
		{[][]byte{[]byte("前"), {0}, []byte(long), []byte("后")}, []string{"前", "\x00", long, "后"}},
		{[]int64{-1 << 63}, []string{"-9223372036854775808"}},
		{[]float64{0.015, -0.125}, []string{"0.015", "-0.125"}},
		{b, []string{"07", "", "\x00\xff"}},
	} {
		testcheck.NoError(t, a.UnmarshalValue(tc.input))
		if !reflect.DeepEqual(a.Array, tc.want) || cap(a.Array) != len(tc.want) {
			t.Fatalf("%T 得到 %#v，容量 %d，期待 %#v", tc.input, a.Array, cap(a.Array), tc.want)
		}
		if len(a.Array) > 0 {
			a.Set(0, "覆盖")
		}
	}
	testcheck.DeepEqual(t, named, list{"003", "甲", "尾"})
	testcheck.Equal(t, string(b[0]), "07")
	testcheck.NoError(t, a.UnmarshalValue(b))
	b[0][0] = '9'
	testcheck.Equal(t, a.Get(0), "07")
	testcheck.Requiref(t, a.UnmarshalValue(`["新",3]`) != nil && a.Get(0) == "07", "失败时改写清单")
}
