package jsondata_test

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/jsondata"
)

// Test数字读取属性 对默认解码的精确整数和 UseNumber 的整个 int64 范围验证两种读取入口。
func Test数字读取属性(t *testing.T) {
	r := rand.New(rand.NewSource(317))
	values := []int64{math.MinInt64, -1 << 53, -1, 0, 1, 1 << 53, 1<<53 + 1, math.MaxInt64}
	for i := 0; i < 500; i++ {
		values = append(values, int64(r.Uint64()), int64(r.Uint64())>>11)
	}
	for _, n := range values {
		input := `{"数量":` + strconv.FormatInt(n, 10) + `}`
		dec := json.NewDecoder(strings.NewReader(input))
		dec.UseNumber()
		doc, err := jsondata.ParseJSONDecoder(dec)
		if err != nil || doc.GetInt("数量") != n || doc.E取值("数量") != n {
			t.Fatalf("UseNumber %d 得到 %v, %v", n, doc, err)
		}
		if n >= -1<<53 && n <= 1<<53 {
			doc, err = jsondata.ParseJSON([]byte(input))
			if err != nil || doc.GetInt("数量") != n || doc.E取值("数量") != n {
				t.Fatalf("默认解码 %d 得到 %v, %v", n, doc, err)
			}
		}
	}
	for _, tc := range []struct {
		value any
		want  int64
	}{
		{int8(-3), -3}, {uint16(9), 9}, {float32(12), 12}, {uint64(math.MaxInt64), math.MaxInt64},
		{float64(math.MinInt64), math.MinInt64}, {float64(math.MaxInt64), 0}, {uint64(math.MaxUint64), 0},
		{math.Inf(1), 0}, {math.NaN(), 0}, {1.5, 0}, {json.Number("9223372036854775808"), 0},
		{nil, 0}, {map[string]any{}, 0}, {true, 0},
	} {
		doc := jsondata.Wrap(map[string]any{"v": tc.value})
		if doc.GetInt("v") != tc.want || doc.E取逻辑值("v") != (tc.value == true) {
			t.Errorf("字段 %v 转换不符", tc.value)
		}
		wantInt := int(tc.want)
		if int64(wantInt) != tc.want {
			wantInt = 0
		}
		if got := doc.Path("v").ToInt(); got != wantInt {
			t.Errorf("%v 得到 %d", tc.value, got)
		}
	}
}

// Test下标边界属性 对空数组、有效索引两端及机器整数极值核对所有读写入口。
func Test下标边界属性(t *testing.T) {
	for n := 0; n <= 32; n++ {
		values := make([]any, n)
		for i := range values {
			values[i] = i
		}
		doc := jsondata.Wrap(map[string]any{"a": values})
		array := doc.Path("a")
		before := doc.String()
		for _, i := range []int{math.MinInt, -2, -1, 0, n - 1, n, n + 1, math.MaxInt} {
			token := strconv.Itoa(i)
			got, err := doc.JSONPointer("/a/" + token)
			if i >= 0 && i < n {
				if err != nil || got.Data() != i || array.Index(i).Data() != i || doc.Path("a."+token).Data() != i {
					t.Fatalf("合法下标 %d/%d 读错", i, n)
				}
				continue
			}
			if err == nil || got != nil || array.Index(i) != nil || doc.Path("a."+token) != nil {
				t.Fatalf("接受了越界读取 %d/%d", i, n)
			}
			_, e1 := doc.SetJSONPointer("x", "/a/"+token)
			_, e2 := array.SetIndex(42, i)
			_, e3 := doc.SetP(nil, "a."+token)
			if e1 == nil || e2 == nil || e3 == nil || doc.DeleteP("a."+token) == nil || doc.ArrayRemoveP(i, "a") == nil || doc.String() != before {
				t.Fatalf("越界写入 %d/%d 修改了 %s", i, n, doc)
			}
		}
		if _, err := doc.ArrayOfSizeP(-1, "a"); err == nil {
			t.Fatal("接受负长度")
		}
		if _, err := array.ArrayOfSizeI(-1, 0); err == nil || doc.String() != before {
			t.Fatal("负长度没有拒绝")
		}
	}
	var empty map[string]any
	if _, err := jsondata.Wrap(empty).SetP(1, "x"); err == nil {
		t.Fatal("向 nil 映射写入")
	}
}

// Test数组操作序列属性 以独立切片模拟交替的追加、展开、替换和删除。
func Test数组操作序列属性(t *testing.T) {
	r := rand.New(rand.NewSource(86))
	for round := 0; round < 32; round++ {
		want := []any{}
		doc := jsondata.New()
		if _, err := doc.ArrayP("a"); err != nil {
			t.Fatal(err)
		}
		for step := 0; step < 96; step++ {
			i := r.Intn(len(want) + 1)
			pair := []any{step, nil}
			var err error
			switch r.Intn(4) {
			case 0:
				err = doc.ArrayAppendP(pair, "a")
				want = append(want, pair)
			case 1:
				err = doc.ArrayConcatP(pair, "a")
				want = append(want, pair...)
			case 2:
				if i == len(want) {
					continue
				}
				_, err = doc.SetP(step, "a."+strconv.Itoa(i))
				want[i] = step
			case 3:
				if i == len(want) {
					continue
				}
				err = doc.DeleteP("a." + strconv.Itoa(i))
				want = append(want[:i], want[i+1:]...)
			}
			if err != nil || !reflect.DeepEqual(doc.Path("a").Data(), want) {
				t.Fatalf("第 %d 轮第 %d 步 %v，期望 %v，实际 %s", round, step, err, want, doc)
			}
		}
	}
}

// Fuzz路径转义 检查分隔符、波浪号和空段按两种表示往返后都能访问同一个键。
func Fuzz路径转义(f *testing.F) {
	for _, seed := range []string{"", "~01", ".", "/", "~1~0~", "a/b.c", "\xff\x00", "中文🌱"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, key string) {
		if len(key) > 4096 {
			t.Skip()
		}
		doc := jsondata.New()
		pointer := "/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(key)
		dot := strings.NewReplacer("~", "~0", ".", "~1").Replace(key)
		if parts, err := jsondata.JSONPointerToSlice(pointer); err != nil || len(parts) != 1 || parts[0] != key {
			t.Fatalf("指针 %q 拆分为 %q，错误 %v", pointer, parts, err)
		}
		if _, err := doc.SetJSONPointer(10, pointer); err != nil {
			t.Fatal(err)
		}
		if doc.Search(key).Data() != 10 || doc.Path(dot).Data() != 10 {
			t.Fatalf("无法读取键 %q", key)
		}
		if _, err := doc.SetP(nil, dot); err != nil {
			t.Fatal(err)
		}
		value, err := doc.JSONPointer(pointer)
		if err != nil || value == nil || value.Data() != nil || !doc.Exists(key) {
			t.Fatalf("键 %q 的 null 与缺失混淆", key)
		}
		if err := doc.Delete(key); err != nil || doc.ExistsP(dot) {
			t.Fatal("删除后键仍存在")
		}
	})
}

// Test查找失败属性 相同路径下，普通查找返回 nil，JSON 指针保留失败位置和原因。
func Test查找失败属性(t *testing.T) {
	for _, path := range []string{"", "a/b"} {
		if parts, err := jsondata.JSONPointerToSlice(path); parts != nil || err == nil {
			t.Fatalf("无效指针 %q 未报错", path)
		}
	}
	for depth := 0; depth <= 12; depth++ {
		root := map[string]any{}
		doc := jsondata.Wrap(root)
		parent := root
		for j := 0; j < depth; j++ {
			child := map[string]any{}
			parent["a"] = child
			parent = child
		}
		parent["值"] = nil
		parent["*"] = depth
		prefix := strings.Repeat("a.", depth)
		if n := doc.Path(prefix + "*"); n == nil || n.Data() != depth {
			t.Fatalf("第 %d 层的对象键 * 未按字面查找", depth)
		}
		for _, tt := range []struct {
			tail, reason string
			index        int
		}{
			{"缺失", "key", depth}, {"值.缺失", "field", depth + 1}, {"*.缺失", "field", depth + 1},
		} {
			path := prefix + tt.tail
			if doc.Path(path) != nil || doc.ExistsP(path) {
				t.Fatalf("路径 %s 误报命中", path)
			}
			ptr := "/" + strings.ReplaceAll(path, ".", "/")
			parts, err := jsondata.JSONPointerToSlice(ptr)
			if err != nil || !reflect.DeepEqual(parts, strings.Split(path, ".")) {
				t.Fatalf("指针 %q 分段错误 %q，%v", ptr, parts, err)
			}
			parts[0] = "修改"
			fresh, _ := jsondata.JSONPointerToSlice(ptr)
			testcheck.Requiref(t, len(fresh) != 0 && fresh[0] != parts[0], "多次拆分共用了返回切片")
			got, err := doc.JSONPointer(ptr)
			want := fmt.Sprintf("failed to resolve path segment '%d': %s '缺失' was not found", tt.index, tt.reason)
			if got != nil || err == nil || err.Error() != want {
				t.Fatalf("指针 %s 得到 %v、%v，期望 %q", ptr, got, err, want)
			}
		}
	}
}

// Test通配结果属性 对照多层星号、空值、字面星号、转义和结果切片的独立性。
func Test通配结果属性(t *testing.T) {
	for _, size := range []int{0, 1, 9, 256, 1024, 1025, 4097} {
		rows := make([]any, size)
		var want []any
		for i := range rows {
			switch i % 5 {
			case 0:
				rows[i] = map[string]any{"a.b": nil}
				want = append(want, nil)
			case 1:
				rows[i] = map[string]any{"a.b": i}
				want = append(want, i)
			case 2:
				rows[i] = map[string]any{"*": i}
			case 3:
				rows[i] = []any{}
			}
		}
		v := jsondata.Wrap([]any{rows, []any{}, nil, rows})
		got := v.Path("*.0.a~1b")
		nested := v.Path("*.*.a~1b")
		if size == 0 {
			testcheck.Requiref(t, got == nil && nested == nil && !v.ExistsP("0.*"), "空数组不应有匹配")
			continue
		}
		if !reflect.DeepEqual(got.Data(), []any{nil, nil}) || !reflect.DeepEqual(nested.Data(), []any{want, want}) {
			t.Fatalf("%d 行的嵌套匹配顺序有误", size)
		}
		clone := v.Path("0.*").Data().([]any)
		clone[0] = "已改"
		testcheck.Requiref(t, v.ExistsP("0.0.a~1b") && v.Path("0.0.a~1b").Data() == nil, "替换通配结果修改了原数组")
		if size >= 3 {
			item, err := v.JSONPointer("/0/2/*")
			if err != nil || item.Data() != 2 {
				t.Fatalf("对象键 * 得到 %v, %v", item, err)
			}
		}
	}
}
