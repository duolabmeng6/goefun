package array_test

import (
	"fmt"

	"github.com/duolabmeng6/goefun/v2/array"
)

// 新建数组并连续追加元素。
func ExampleNewStrArray() {
	a := array.NewStrArray()
	fmt.Println(a.Append("春", "夏").Slice())
	// Output:
	// [春 夏]
}

// 先预留空间，再填入第一个元素。
func ExampleNewStrArraySize() {
	a := array.NewStrArraySize(1, 4)
	a.Set(0, "首项")
	fmt.Println(a.Slice())
	// Output:
	// [首项]
}

// 修改源切片，观察数组是否随之改变。
func ExampleNewStrArrayFrom() {
	原始 := []string{"旧"}
	a := array.NewStrArrayFrom(原始)
	原始[0] = "新"
	fmt.Println(a.Get(0))
	// Output:
	// 新
}

// 修改源切片，观察数组是否随之改变。
func ExampleNewStrArrayFromCopy() {
	原始 := []string{"旧"}
	a := array.NewStrArrayFromCopy(原始)
	原始[0] = "新"
	fmt.Println(a.Get(0))
	// Output:
	// 旧
}

// 新建文本数组并加入首项。
func ExampleNew文本型数组() {
	a := array.New文本型数组()
	a.E加入成员("明信片")
	fmt.Println(a.E取值(0))
	// Output:
	// 明信片
}

// 替换第二个元素。
func ExampleStrArray_Set() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Set(1, "丙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 丙]
}

// 整体换成新的字符串切片。
func ExampleStrArray_SetArray() {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.SetArray([]string{"乙", "丙"})
	fmt.Println(a.Slice())
	// Output:
	// [乙 丙]
}

// 用短切片覆盖数组开头。
func ExampleStrArray_Replace() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Replace([]string{"丙"})
	fmt.Println(a.Slice())
	// Output:
	// [丙 乙]
}

// 按字典序降序排列。
func ExampleStrArray_Sort() {
	a := array.NewStrArrayFrom([]string{"b", "a", "c"})
	a.Sort(true)
	fmt.Println(a.Slice())
	// Output:
	// [c b a]
}

// 按字符串的字节长度排序。
func ExampleStrArray_SortFunc() {
	a := array.NewStrArrayFrom([]string{"甲", "a", "b"})
	a.SortFunc(func(x, y string) bool { return len(x) < len(y) })
	fmt.Println(a.Slice())
	// Output:
	// [a b 甲]
}

// 在下标 1 前插入。
func ExampleStrArray_InsertBefore() {
	a := array.NewStrArrayFrom([]string{"甲", "丙"})
	a.InsertBefore(1, "乙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙 丙]
}

// 在首项后插入。
func ExampleStrArray_InsertAfter() {
	a := array.NewStrArrayFrom([]string{"甲", "丙"})
	a.InsertAfter(0, "乙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙 丙]
}

// 在左侧依次加入两项。
func ExampleStrArray_PushLeft() {
	a := array.NewStrArrayFrom([]string{"丙"})
	a.PushLeft("甲", "乙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙 丙]
}

// 在右侧追加两项。
func ExampleStrArray_PushRight() {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.PushRight("乙", "丙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙 丙]
}

// 一次追加多个字符串。
func ExampleStrArray_Append() {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Append("乙", "丙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙 丙]
}

// 清空数组。
func ExampleStrArray_Clear() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Clear()
	fmt.Println(a.Slice())
	// Output:
	// []
}

// 去掉两个相同的值。
func ExampleStrArray_Unique() {
	a := array.NewStrArrayFrom([]string{"a", "b", "a"})
	a.Unique()
	fmt.Println(a.Slice())
	// Output:
	// [a b]
}

// 从现有元素填到数组尾部以外。
func ExampleStrArray_Fill() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Fill(1, 2, "丙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 丙 丙]
}

// 在数组左侧补齐空位。
func ExampleStrArray_Pad() {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.Pad(-3, "〇")
	fmt.Println(a.Slice())
	// Output:
	// [〇 〇 甲]
}

// 翻转成员顺序。
func ExampleStrArray_Reverse() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	a.Reverse()
	fmt.Println(a.Slice())
	// Output:
	// [丙 乙 甲]
}

// 在末尾加入一个成员。
func ExampleStrArray_E加入成员() {
	a := array.NewStrArrayFrom([]string{"甲"})
	a.E加入成员("乙")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙]
}

// 删除下标 0 的成员。
func ExampleStrArray_E删除成员() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.E删除成员(0)
	fmt.Println(a.Slice())
	// Output:
	// [乙]
}

// 一次清除全部成员。
func ExampleStrArray_E清除数组() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.E清除数组()
	fmt.Println(a.Slice())
	// Output:
	// []
}

// 传 false 按升序排列。
func ExampleStrArray_E数组排序() {
	a := array.NewStrArrayFrom([]string{"b", "a", "c"})
	a.E数组排序(false)
	fmt.Println(a.Slice())
	// Output:
	// [a b c]
}

// 在第一个成员前插入。
func ExampleStrArray_E插入成员() {
	a := array.NewStrArrayFrom([]string{"乙"})
	a.E插入成员(0, "甲")
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙]
}

// 以下标 1 读取第二项。
func ExampleStrArray_Get() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.Get(1))
	// Output:
	// 乙
}

// 累加文本表示的整数。
func ExampleStrArray_Sum() {
	a := array.NewStrArrayFrom([]string{"1", "2", "3"})
	fmt.Println(a.Sum())
	// Output:
	// 6
}

// 查询元素总数。
func ExampleStrArray_Len() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.Len())
	// Output:
	// 2
}

// 检查成员是否存在。
func ExampleStrArray_Contains() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.Contains("乙"))
	// Output:
	// true
}

// 返回第一次出现的位置。
func ExampleStrArray_Search() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "乙"})
	fmt.Println(a.Search("乙"))
	// Output:
	// 1
}

// 连接多段文本。
func ExampleStrArray_Join() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.Join("-"))
	// Output:
	// 甲-乙
}

// 查看带引号的文本表示。
func ExampleStrArray_String() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.String())
	// Output:
	// ["甲","乙"]
}

// 统计已加入的成员。
func ExampleStrArray_E取数组成员数() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.E取数组成员数())
	// Output:
	// 2
}

// 从 0 起算读取首项。
func ExampleStrArray_E取值() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	fmt.Println(a.E取值(0))
	// Output:
	// 甲
}

// 移除中间的一项。
func ExampleStrArray_Remove() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.Remove(1)
	fmt.Println(取出, a.Slice())
	// Output:
	// 乙 [甲 丙]
}

// 按值删除成员。
func ExampleStrArray_RemoveValue() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.RemoveValue("乙")
	fmt.Println(取出, a.Slice())
	// Output:
	// true [甲 丙]
}

// 从左侧取出并移除一项。
func ExampleStrArray_PopLeft() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.PopLeft()
	fmt.Println(取出, a.Slice())
	// Output:
	// 甲 [乙 丙]
}

// 从右侧取出并移除一项。
func ExampleStrArray_PopRight() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.PopRight()
	fmt.Println(取出, a.Slice())
	// Output:
	// 丙 [甲 乙]
}

// 取出最左边的两项。
func ExampleStrArray_PopLefts() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.PopLefts(2)
	fmt.Println(取出, a.Slice())
	// Output:
	// [甲 乙] [丙]
}

// 取出最右边的两项。
func ExampleStrArray_PopRights() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	取出 := a.PopRights(2)
	fmt.Println(取出, a.Slice())
	// Output:
	// [乙 丙] [甲]
}

// 取左闭右开区间。
func ExampleStrArray_Range() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	fmt.Println(a.Range(0, 2))
	// Output:
	// [甲 乙]
}

// 从倒数第二项起截取。
func ExampleStrArray_SubSlice() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	fmt.Println(a.SubSlice(-2))
	// Output:
	// [乙 丙]
}

// 每两项分为一组。
func ExampleStrArray_Chunk() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	fmt.Println(a.Chunk(2))
	// Output:
	// [[甲 乙] [丙]]
}

// 将数组转成接口切片。
func ExampleStrArray_Interfaces() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	fmt.Println(a.Interfaces())
	// Output:
	// [甲 乙 丙]
}

// 统计相同成员的数量。
func ExampleStrArray_CountValues() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	fmt.Println(a.CountValues())
	// Output:
	// map[丙:1 乙:1 甲:1]
}

// 修改副本，确认原数组保留原值。
func ExampleStrArray_Slice() {
	a := array.NewStrArray(true).Append("甲")
	b := a.Slice()
	b[0] = "乙"
	fmt.Println(a.Get(0), b[0])
	// Output:
	// 甲 乙
}

// 修改副本，确认原数组保留原值。
func ExampleStrArray_Clone() {
	a := array.NewStrArray(true).Append("甲")
	b := a.Clone()
	b.Set(0, "乙")
	fmt.Println(a.Get(0), b.Get(0))
	// Output:
	// 甲 乙
}

// 随机取出一项，观察剩余数量。
func ExampleStrArray_PopRand() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	item := a.PopRand()
	fmt.Println(item == "甲" || item == "乙", a.Len())
	// Output:
	// true 1
}

// 随机读取一项，检查它来自原数组。
func ExampleStrArray_Rand() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	item := a.Rand()
	fmt.Println(item == "甲" || item == "乙", a.Len())
	// Output:
	// true 2
}

// 随机取出两项，观察剩余数量。
func ExampleStrArray_PopRands() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	items := a.PopRands(2)
	fmt.Println(len(items), a.Len())
	// Output:
	// 2 1
}

// 随机读取两项并保留原数组。
func ExampleStrArray_Rands() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	items := a.Rands(2)
	fmt.Println(len(items), a.Len())
	// Output:
	// 2 3
}

// 分两批抽取订单。第二批只有一项，只处理本次写入的前 n 项。
func ExampleStrArray_PopRandsInto() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	buf := make([]string, 2)
	for a.Len() > 0 {
		n := a.PopRandsInto(buf)
		fmt.Println(len(buf[:n]), a.Len())
	}
	// Output:
	// 2 1
	// 1 0
}

// 复用抽查清单。货品不足时，末项仍是原值。
func ExampleStrArray_RandsInto() {
	a := array.NewStrArrayFrom([]string{"茶", "茶"})
	buf := []string{"", "", "预留"}
	n := a.RandsInto(buf)
	fmt.Println(buf[:n], buf[n:], a.Len())
	// Output:
	// [茶 茶] [预留] 2
}

// 打乱后检查成员仍然存在。
func ExampleStrArray_Shuffle() {
	a := array.NewStrArrayFrom([]string{"甲", "乙", "丙"})
	a.Shuffle()
	fmt.Println(a.Len(), a.Contains("乙"))
	// Output:
	// 3 true
}

// 按正序访问成员，输出下标和值。
func ExampleStrArray_Iterator() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.Iterator(func(i int, s string) bool { fmt.Println(i, s); return true })
	// Output:
	// 0 甲
	// 1 乙
}

// 按正序访问成员，输出下标和值。
func ExampleStrArray_IteratorAsc() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.IteratorAsc(func(i int, s string) bool { fmt.Println(i, s); return true })
	// Output:
	// 0 甲
	// 1 乙
}

// 按逆序访问成员，输出下标和值。
func ExampleStrArray_IteratorDesc() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	a.IteratorDesc(func(i int, s string) bool { fmt.Println(i, s); return true })
	// Output:
	// 1 乙
	// 0 甲
}

// 在写锁保护下修改首项。
func ExampleStrArray_LockFunc() {
	a := array.NewStrArray(true).Append("甲", "乙")
	a.LockFunc(func(s []string) { s[0] = "丙" })
	fmt.Println(a.Slice())
	// Output:
	// [丙 乙]
}

// 在读锁保护下访问元素。
func ExampleStrArray_RLockFunc() {
	a := array.NewStrArray(true).Append("甲", "乙")
	a.RLockFunc(func(s []string) { fmt.Println(s[1]) })
	// Output:
	// 乙
}

// 把字符串数组编码为 JSON。
func ExampleStrArray_MarshalJSON() {
	a := array.NewStrArrayFrom([]string{"甲", "乙"})
	data, err := a.MarshalJSON()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// Output:
	// ["甲","乙"]
}

// 将JSON读入文本数组。
func ExampleStrArray_UnmarshalJSON() {
	var a array.StrArray
	if err := a.UnmarshalJSON([]byte(`["甲","乙"]`)); err != nil {
		panic(err)
	}
	fmt.Println(a.Slice())
	// Output:
	// [甲 乙]
}

// 将整数切片读入文本数组。
func ExampleStrArray_UnmarshalValue() {
	var a array.StrArray
	if err := a.UnmarshalValue([]int{1, 2}); err != nil {
		panic(err)
	}
	fmt.Println(a.Slice())
	// Output:
	// [1 2]
}
