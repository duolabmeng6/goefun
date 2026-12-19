package ecore_test

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/ecore"
)

// TestNewStrArray 检查新数组没有元素。
func TestNewStrArray(t *testing.T) {
	if got := ecore.NewStrArray(true).Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestNewStrArraySize 核对初始长度、容量和零值。
func TestNewStrArraySize(t *testing.T) {
	a := ecore.NewStrArraySize(2, 5)
	if a.Len() != 2 || cap(a.Array) != 5 || a.Get(0) != "" {
		t.Fatalf("初始值 %#v，容量 %d", a.Array, cap(a.Array))
	}
}

// TestNewStrArrayFrom 核对数组与输入切片的存储关系。
func TestNewStrArrayFrom(t *testing.T) {
	原始 := []string{"旧"}
	a := ecore.NewStrArrayFrom(原始)
	原始[0] = "新"
	if got := a.Get(0); got != "新" {
		t.Errorf("得到 %v，期望 %v", got, "新")
	}
}

// TestNewStrArrayFromCopy 核对数组与输入切片的存储关系。
func TestNewStrArrayFromCopy(t *testing.T) {
	原始 := []string{"旧"}
	a := ecore.NewStrArrayFromCopy(原始)
	原始[0] = "新"
	if got := a.Get(0); got != "旧" {
		t.Errorf("得到 %v，期望 %v", got, "旧")
	}
}

// TestNew文本型数组 检查默认启用锁时切片副本不会改写原数组。
func TestNew文本型数组(t *testing.T) {
	a := ecore.New文本型数组().Append("甲")
	s := a.Slice()
	s[0] = "乙"
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_Set 验证首个元素可替换。
func TestStrArray_Set(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.Set(0, "新")
	if got := a.Join(""); got != "新" {
		t.Errorf("得到 %v，期望 %v", got, "新")
	}
}

// TestStrArray_SetArray 验证传入 nil 会移除旧成员。
func TestStrArray_SetArray(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙"})
	a.SetArray(nil)
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_Replace 验证过长输入不会扩充数组。
func TestStrArray_Replace(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.Replace([]string{"乙", "丙"})
	if got := a.Join(""); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestStrArray_Sort 验证默认升序排列。
func TestStrArray_Sort(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"b", "a", "c"})
	a.Sort()
	if got := a.Join(""); got != "abc" {
		t.Errorf("得到 %v，期望 %v", got, "abc")
	}
}

// TestStrArray_SortFunc 验证按字节长度的自定义排序。
func TestStrArray_SortFunc(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "a"})
	a.SortFunc(func(x, y string) bool { return len(x) < len(y) })
	if got := a.Join(""); got != "a甲" {
		t.Errorf("得到 %v，期望 %v", got, "a甲")
	}
}

// TestStrArray_InsertBefore 验证在末尾位置插入。
func TestStrArray_InsertBefore(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.InsertBefore(1, "乙")
	if got := a.Join(""); got != "甲乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲乙")
	}
}

// TestStrArray_InsertAfter 验证在最后一项后插入。
func TestStrArray_InsertAfter(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.InsertAfter(0, "乙")
	if got := a.Join(""); got != "甲乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲乙")
	}
}

// TestStrArray_PushLeft 验证对空数组头插。
func TestStrArray_PushLeft(t *testing.T) {
	a := ecore.NewStrArray()
	a.PushLeft("甲")
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_PushRight 验证对空数组尾插。
func TestStrArray_PushRight(t *testing.T) {
	a := ecore.NewStrArray()
	a.PushRight("甲")
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_Append 验证没有参数时保留原值。
func TestStrArray_Append(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.Append()
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_Clear 验证所有成员都被移除。
func TestStrArray_Clear(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.Clear()
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_Unique 验证相邻两项去重。
func TestStrArray_Unique(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"a", "a", "b"})
	a.Unique()
	if got := a.Join(""); got != "ab" {
		t.Errorf("得到 %v，期望 %v", got, "ab")
	}
}

// TestStrArray_Fill 验证负起点从首项开始。
func TestStrArray_Fill(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙"})
	a.Fill(-1, 1, "替")
	if got := a.Join(""); got != "替乙" {
		t.Errorf("得到 %v，期望 %v", got, "替乙")
	}
}

// TestStrArray_Pad 核对两侧补足、保持已有长度以及链式调用的接收者。
func TestStrArray_Pad(t *testing.T) {
	for _, tc := range []struct {
		size int
		want string
	}{
		{-4, "〇〇甲乙"}, {-2, "甲乙"}, {-1, "甲乙"}, {0, "甲乙"}, {1, "甲乙"}, {2, "甲乙"}, {4, "甲乙〇〇"},
	} {
		a := ecore.NewStrArrayFrom([]string{"甲", "乙"})
		if result := a.Pad(tc.size, "〇"); result != a {
			t.Errorf("长度 %d 未返回原数组", tc.size)
		}
		if got := a.Join(""); got != tc.want {
			t.Errorf("长度 %d 得到 %q，期望 %q", tc.size, got, tc.want)
		}
	}
}

// TestStrArray_Reverse 验证偶数个元素的翻转。
func TestStrArray_Reverse(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙"})
	a.Reverse()
	if got := a.Join(""); got != "乙甲" {
		t.Errorf("得到 %v，期望 %v", got, "乙甲")
	}
}

// TestStrArray_E加入成员 验证加入第一个成员。
func TestStrArray_E加入成员(t *testing.T) {
	a := ecore.NewStrArray()
	a.E加入成员("首")
	if got := a.Join(""); got != "首" {
		t.Errorf("得到 %v，期望 %v", got, "首")
	}
}

// TestStrArray_E删除成员 验证负下标不会删除成员。
func TestStrArray_E删除成员(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.E删除成员(-1)
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_E清除数组 验证清空后可以重新使用。
func TestStrArray_E清除数组(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.E清除数组()
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
	a.E加入成员("新")
	if got := a.Join(""); got != "新" {
		t.Errorf("得到 %v，期望 %v", got, "新")
	}
}

// TestStrArray_E数组排序 验证传 true 时按降序排列。
func TestStrArray_E数组排序(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"a", "b", "c"})
	a.E数组排序(true)
	if got := a.Join(""); got != "cba" {
		t.Errorf("得到 %v，期望 %v", got, "cba")
	}
}

// TestStrArray_E插入成员 验证在长度处插入等同于追加。
func TestStrArray_E插入成员(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	a.E插入成员(1, "乙")
	if got := a.Join(""); got != "甲乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲乙")
	}
}

// TestStrArray_Get 验证按下标读取成员。
func TestStrArray_Get(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got := a.Get(0); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_Sum 验证空数组上的返回值。
func TestStrArray_Sum(t *testing.T) {
	a := ecore.NewStrArray()
	if got := a.Sum(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestStrArray_Len 验证空数组上的返回值。
func TestStrArray_Len(t *testing.T) {
	a := ecore.NewStrArray()
	if got := a.Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestStrArray_Contains 验证未找到成员时的结果。
func TestStrArray_Contains(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got := a.Contains("缺"); got != false {
		t.Errorf("得到 %v，期望 %v", got, false)
	}
}

// TestStrArray_Search 验证未找到成员时的结果。
func TestStrArray_Search(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got := a.Search("乙"); got != -1 {
		t.Errorf("得到 %v，期望 %v", got, -1)
	}
}

// TestStrArray_Join 验证空数组上的返回值。
func TestStrArray_Join(t *testing.T) {
	a := ecore.NewStrArray()
	if got := a.Join(","); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_String 验证空数组上的返回值。
func TestStrArray_String(t *testing.T) {
	a := ecore.NewStrArray()
	if got := a.String(); got != "[]" {
		t.Errorf("得到 %v，期望 %v", got, "[]")
	}
}

// TestStrArray_E取数组成员数 验证空数组上的返回值。
func TestStrArray_E取数组成员数(t *testing.T) {
	a := ecore.NewStrArray()
	if got := a.E取数组成员数(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestStrArray_E取值 验证按下标读取成员。
func TestStrArray_E取值(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙"})
	if got := a.E取值(1); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestStrArray_Remove 同时核对返回值和剩余成员。
func TestStrArray_Remove(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got, want := a.Remove(2), ""; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_RemoveValue 同时核对返回值和剩余成员。
func TestStrArray_RemoveValue(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "甲"})
	if got, want := a.RemoveValue("甲"), true; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_PopLeft 同时核对返回值和剩余成员。
func TestStrArray_PopLeft(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got, want := a.PopLeft(), "甲"; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_PopRight 同时核对返回值和剩余成员。
func TestStrArray_PopRight(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got, want := a.PopRight(), "甲"; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_PopLefts 同时核对返回值和剩余成员。
func TestStrArray_PopLefts(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got, want := a.PopLefts(3), []string{"甲"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_PopRights 同时核对返回值和剩余成员。
func TestStrArray_PopRights(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got, want := a.PopRights(3), []string{"甲"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Join(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestStrArray_Range 验证区间裁剪。
func TestStrArray_Range(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	if got, want := a.Range(-1, 9), []string{"甲", "乙", "丙"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_SubSlice 验证负长度向前取值。
func TestStrArray_SubSlice(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	if got, want := a.SubSlice(2, -1), []string{"乙"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_Chunk 核对残组、非法长度、空输入以及分组和原数组共享的元素。
func TestStrArray_Chunk(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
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
	if got := ecore.NewStrArray().Chunk(2); got != nil {
		t.Errorf("空输入分组为 %#v", got)
	}
	a.Chunk(2)[1][0] = "丁"
	if got := a.Get(2); got != "丁" {
		t.Errorf("修改分组后原数组末项为 %q", got)
	}
}

// TestStrArray_Interfaces 验证接口切片中保存字符串。
func TestStrArray_Interfaces(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	if got, want := a.Interfaces(), []interface{}{"甲", "乙", "丙"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_CountValues 验证每个不同成员的计数。
func TestStrArray_CountValues(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	if got, want := a.CountValues(), map[string]int{"甲": 1, "乙": 1, "丙": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_Slice 检查底层存储是否独立。
func TestStrArray_Slice(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	s := a.Slice()
	s[0] = "乙"
	if got := a.Join(""); got != "乙" {
		t.Errorf("得到 %v，期望 %v", got, "乙")
	}
}

// TestStrArray_Clone 检查底层存储是否独立。
func TestStrArray_Clone(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	b := a.Clone()
	a.Set(0, "乙")
	if got := b.Get(0); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
}

// TestStrArray_PopRand 通过成员集合或数量验证随机操作。
func TestStrArray_PopRand(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got := a.PopRand(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := a.Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestStrArray_Rand 通过成员集合或数量验证随机操作。
func TestStrArray_Rand(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲"})
	if got := a.Rand(); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if got := a.Len(); got != 1 {
		t.Errorf("得到 %v，期望 %v", got, 1)
	}
}

// TestStrArray_PopRands 通过成员集合或数量验证随机操作。
func TestStrArray_PopRands(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"a", "b"})
	items := a.PopRands(5)
	sort.Strings(items)
	if got, want := items, []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestStrArray_Rands 通过成员集合或数量验证随机操作。
func TestStrArray_Rands(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"a", "b"})
	items := a.Rands(5)
	sort.Strings(items)
	if got, want := items, []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
	if got := a.Len(); got != 2 {
		t.Errorf("得到 %v，期望 %v", got, 2)
	}
}

// TestStrArray_Shuffle 通过成员集合或数量验证随机操作。
func TestStrArray_Shuffle(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "甲"})
	a.Shuffle()
	if got, want := a.CountValues(), map[string]int{"甲": 2, "乙": 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_Iterator 验证首次回调返回 false 后立即停止。
func TestStrArray_Iterator(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.Iterator(func(i int, s string) bool { got = append(got, i); return false })
	if got, want := got, []int{0}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_IteratorAsc 验证首次回调返回 false 后立即停止。
func TestStrArray_IteratorAsc(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.IteratorAsc(func(i int, s string) bool { got = append(got, i); return false })
	if got, want := got, []int{0}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_IteratorDesc 验证首次回调返回 false 后立即停止。
func TestStrArray_IteratorDesc(t *testing.T) {
	a := ecore.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	var got []int
	a.IteratorDesc(func(i int, s string) bool { got = append(got, i); return false })
	if got, want := got, []int{2}; !reflect.DeepEqual(got, want) {
		t.Errorf("得到 %#v，期望 %#v", got, want)
	}
}

// TestStrArray_LockFunc 验证回调修改作用于底层切片。
func TestStrArray_LockFunc(t *testing.T) {
	a := ecore.NewStrArray(true).Append("甲", "乙")
	a.LockFunc(func(s []string) { s[1] = "新" })
	if got := a.Join(""); got != "甲新" {
		t.Errorf("得到 %v，期望 %v", got, "甲新")
	}
}

// TestStrArray_RLockFunc 验证回调收到完整切片。
func TestStrArray_RLockFunc(t *testing.T) {
	a := ecore.NewStrArray(true).Append("甲", "乙")
	var seen string
	a.RLockFunc(func(s []string) { seen = strings.Join(s, "-") })
	if got := seen; got != "甲-乙" {
		t.Errorf("得到 %v，期望 %v", got, "甲-乙")
	}
}

// TestStrArray_MarshalJSON 检查双引号在 JSON 中被转义。
func TestStrArray_MarshalJSON(t *testing.T) {
	a := ecore.NewStrArray().Append(`a"b`)
	data, err := a.MarshalJSON()
	if err != nil || string(data) != `["a\"b"]` {
		t.Fatalf("编码 %s，错误 %v", data, err)
	}
}

// TestStrArray_UnmarshalJSON 验证零值接收者及无效 JSON 的错误反馈。
func TestStrArray_UnmarshalJSON(t *testing.T) {
	var a ecore.StrArray
	if err := a.UnmarshalJSON([]byte(`["甲"]`)); err != nil {
		t.Fatal(err)
	}
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if err := a.UnmarshalJSON([]byte("[")); err == nil {
		t.Fatal("无效 JSON 未返回错误")
	}
}

// TestStrArray_UnmarshalValue 验证零值接收者及无效 JSON 的错误反馈。
func TestStrArray_UnmarshalValue(t *testing.T) {
	var a ecore.StrArray
	if err := a.UnmarshalValue([]byte(`["甲"]`)); err != nil {
		t.Fatal(err)
	}
	if got := a.Join(""); got != "甲" {
		t.Errorf("得到 %v，期望 %v", got, "甲")
	}
	if err := a.UnmarshalValue([]byte("[")); err == nil {
		t.Fatal("无效 JSON 未返回错误")
	}
}
