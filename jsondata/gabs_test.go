package jsondata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// 核验 保留具体断言所在的测试行号，区分类型、值和缺失的节点。
type 核验 struct{ *testing.T }

// 等于 比较 JSON 值和类型，包括数字类型与空切片。
func (c 核验) 等于(got, want any) {
	c.Helper()
	if !reflect.DeepEqual(got, want) {
		c.Errorf("得到 %T(%#v)，期望 %T(%#v)", got, got, want, want)
	}
}

// 节点 检查解析、写入或查找结果，失败时停止本例，避免继续使用无效节点。
func (c 核验) 节点(node *Container, err error) *Container {
	c.Helper()
	c.成功(err)
	if node == nil {
		c.Fatal("期望操作返回节点")
	}
	return node
}

// 成功 在后续操作依赖本次结果时先检查错误。
func (c 核验) 成功(err error) {
	c.Helper()
	if err != nil {
		c.Fatal(err)
	}
}

// 失败 断言该调用拒绝了无效输入。
func (c 核验) 失败(err error) {
	c.Helper()
	if err == nil {
		c.Error("期望返回错误")
	}
}

// TestBasic 验证对象的分段路径、数值转换和缺失字段。
func TestBasic(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{"test":{"value":10},"test2":20}`)
	val := c.节点(ParseJSON(sample))
	c.等于(val.Search("test", "value").Data(), 10.0)
	c.等于(val.Search("test2", "value").Data(), nil)
	c.等于(val.Search("test2").Data(), 20.0)
	c.等于(val.Bytes(), sample)
}

// TestNilMethods 核对空接收者的读取与序列化结果。
func TestNilMethods(t *testing.T) {
	c := 核验{t}
	var n *Container
	c.等于(n.String(), "null")
	c.等于(string(n.Bytes()), "null")
	c.等于(n.Search("foo", "bar"), n)
	c.等于(n.Path("foo.bar"), n)
	_, err := n.Array("foo")
	c.失败(err)
	c.失败(n.ArrayAppend("foo", "bar"))
	c.失败(n.ArrayRemove(1, "foo", "bar"))
	c.等于(n.Exists("foo", "bar"), false)
	c.等于(n.Index(1), n)
	c.等于(n.Children(), []*Container(nil))
	c.等于(len(n.ChildrenMap()), 0)
	c.失败(n.Delete("foo"))
}

var bigSample = []byte(`{
	"a": {
		"nested1": {
			"value1": 5
		}
	},
	"": {
		"can we access": "this?"
	},
	"what/a/pain": "ouch1",
	"what~a~pain": "ouch2",
	"what~/a/~pain": "ouch3",
	"what.a.pain": "ouch4",
	"what~.a.~pain": "ouch5",
	"b": 10,
	"c": [
		"first",
		"second",
		{
			"nested2": {
				"value2": 15
			}
		},
		[
			"fifth",
			"sixth"
		],
		"fourth"
	],
	"d": {
		"": {
			"what about": "this?"
		}
	}
}`)

var pathCases = []struct {
	pointer    string
	dotPath    string
	want       string
	pointerErr string
}{
	{
		pointer:    "foo",
		dotPath:    "foo",
		want:       "null",
		pointerErr: "failed to resolve JSON pointer: path must begin with '/'",
	},
	{
		pointer:    "/a/doesnotexist",
		dotPath:    "a.doesnotexist",
		want:       "null",
		pointerErr: "failed to resolve path segment '1': key 'doesnotexist' was not found",
	},
	{
		pointer: "/a",
		dotPath: "a",
		want:    `{"nested1":{"value1":5}}`,
	},
	{
		pointer: "/what~1a~1pain",
		dotPath: "what/a/pain",
		want:    `"ouch1"`,
	},
	{
		pointer: "/what~0a~0pain",
		dotPath: "what~0a~0pain",
		want:    `"ouch2"`,
	},
	{
		pointer: "/what~0~1a~1~0pain",
		dotPath: "what~0/a/~0pain",
		want:    `"ouch3"`,
	},
	{
		pointer: "/what.a.pain",
		dotPath: "what~1a~1pain",
		want:    `"ouch4"`,
	},
	{
		pointer: "/what~0.a.~0pain",
		dotPath: "what~0~1a~1~0pain",
		want:    `"ouch5"`,
	},
	{
		pointer: "/",
		dotPath: "",
		want:    `{"can we access":"this?"}`,
	},
	{
		pointer: "//can we access",
		dotPath: ".can we access",
		want:    `"this?"`,
	},
	{
		pointer: "/d/",
		dotPath: "d.",
		want:    `{"what about":"this?"}`,
	},
	{
		pointer: "/d//what about",
		dotPath: "d..what about",
		want:    `"this?"`,
	},
	{
		pointer: "/c/1",
		dotPath: "c.1",
		want:    `"second"`,
	},
	{
		pointer: "/c/2/nested2/value2",
		dotPath: "c.2.nested2.value2",
		want:    `15`,
	},
	{
		pointer:    "/c/notindex/value2",
		dotPath:    "c.notindex.value2",
		want:       "null",
		pointerErr: `failed to resolve path segment '1': found array but segment value 'notindex' could not be parsed into array index: strconv.Atoi: parsing "notindex": invalid syntax`,
	},
	{
		pointer:    "/c/10/value2",
		dotPath:    "c.10.value2",
		want:       "null",
		pointerErr: `failed to resolve path segment '1': found array but index '10' exceeded target array size of '5'`,
	},
}

// TestJSONPointer 核对 JSON 指针的转义、定位和错误。
func TestJSONPointer(t *testing.T) {
	root := 核验{t}.节点(ParseJSON(bigSample))
	for _, tc := range pathCases {
		t.Run(tc.pointer, func(t *testing.T) {
			c := 核验{t}
			result, err := root.JSONPointer(tc.pointer)
			if tc.pointerErr != "" {
				if err == nil {
					t.Fatalf("期望错误 %q", tc.pointerErr)
				}
				c.等于(err.Error(), tc.pointerErr)
				return
			}
			c.成功(err)
			c.等于(result.String(), tc.want)
		})
	}
}

// TestDotPath 核对点分路径中的特殊字符。
func TestDotPath(t *testing.T) {
	root := 核验{t}.节点(ParseJSON(bigSample))
	for _, tc := range pathCases {
		t.Run(tc.dotPath, func(t *testing.T) { 核验{t}.等于(root.Path(tc.dotPath).String(), tc.want) })
	}
}

// TestArrayWildcard 验证数组通配符按顺序收集匹配项。
func TestArrayWildcard(t *testing.T) {
	c := 核验{t}
	val := c.节点(ParseJSON([]byte(`{"test":[{"value":10},{"value":20}]}`)))
	c.等于(val.Search("test", "0", "value").Data(), 10.0)
	c.等于(val.Search("test", "1", "value").Data(), 20.0)
	c.等于(val.Search("test", "*", "value").Data(), []any{10.0, 20.0})
	c.等于(val.Search("test", "*", "notmatched"), (*Container)(nil))
	c.等于(val.Search("test", "*").Data(), []any{map[string]any{"value": 10.0}, map[string]any{"value": 20.0}})
}

// TestArrayAppendWithSet 验证通过路径在数组末尾追加元素。
func TestArrayAppendWithSet(t *testing.T) {
	c := 核验{t}
	gObj := New()
	c.节点(gObj.Set([]interface{}{}, "foo"))
	c.节点(gObj.Set(1, "foo", "-"))
	c.节点(gObj.Set([]interface{}{}, "foo", "-", "baz"))
	c.节点(gObj.Set(2, "foo", "1", "baz", "-"))
	c.节点(gObj.Set(3, "foo", "1", "baz", "-"))
	c.节点(gObj.Set(4, "foo", "-"))

	exp := `{"foo":[1,{"baz":[2,3]},4]}`
	c.等于(gObj.String(), exp)
}

// TestExists 区分显式 null、已有值和缺失键。
func TestExists(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{"test":{"value":10,"nullvalue":null},"test2":20,"testnull":null}`)

	val := c.节点(ParseJSON(sample))

	paths := []struct {
		Path   []string
		Exists bool
	}{
		{[]string{"one", "two", "three"}, false},
		{[]string{"test"}, true},
		{[]string{"test", "value"}, true},
		{[]string{"test", "nullvalue"}, true},
		{[]string{"test2"}, true},
		{[]string{"testnull"}, true},
		{[]string{"test2", "value"}, false},
		{[]string{"test", "value2"}, false},
		{[]string{"test", "VALUE"}, false},
	}

	for _, p := range paths {
		if exp, actual := p.Exists, val.Exists(p.Path...); exp != actual {
			t.Errorf("Wrong result from Exists: %v != %v, for path: %v", exp, actual, p.Path)
		}
		if exp, actual := p.Exists, val.ExistsP(strings.Join(p.Path, ".")); exp != actual {
			t.Errorf("Wrong result from ExistsP: %v != %v, for path: %v", exp, actual, p.Path)
		}
	}
}

// TestExistsWithArrays 核对数组嵌套在不同层级时已有键和缺失键的查找结果。
func TestExistsWithArrays(t *testing.T) {
	type query struct {
		path []string
		want bool
	}
	tests := []struct {
		sample  string
		queries []query
	}{
		{
			sample: `{"foo":{"bar":{"baz":[10, 2, 3]}}}`,
			queries: []query{
				{[]string{"foo", "bar", "baz"}, true},
			},
		},
		{
			sample: `{"foo":{"bar":[{"baz":10},{"baz":2},{"baz":3}]}}`,
			queries: []query{
				{[]string{"foo", "bar", "0", "baz"}, true},
				{[]string{"foo", "bar", "1", "baz_NOPE"}, false},
			},
		},
		{
			sample: `{"foo":[{"bar":{"baz":10}},{"bar":{"baz":2}},{"bar":{"baz":3}}]}`,
			queries: []query{
				{[]string{"foo", "0", "bar", "baz"}, true},
				{[]string{"foo", "0", "bar", "baz_NOPE"}, false},
			},
		},
		{
			sample: `[{"foo":{"bar":{"baz":10}}},{"foo":{"bar":{"baz":2}}},{"foo":{"bar":{"baz":3}}}]`,
			queries: []query{
				{[]string{"0", "foo", "bar", "baz"}, true},
				{[]string{"0", "foo", "bar", "baz_NOPE"}, false},
			},
		},
	}

	for _, test := range tests {
		val, err := ParseJSON([]byte(test.sample))
		if err != nil {
			t.Errorf("Failed to parse %s: %v", test.sample, err)
			return
		}
		for _, q := range test.queries {
			if got := val.Exists(q.path...); got != q.want {
				t.Errorf("Exists(%q) = %t, want %t", q.path, got, q.want)
			}
		}
	}
}

// TestBasicWithBuffer 核对从读取器解析 JSON 的结果。
func TestBasicWithBuffer(t *testing.T) {
	sample := bytes.NewReader([]byte(`{"test":{"value":10},"test2":20}`))

	_, err := ParseJSONBuffer(sample)
	if err != nil {
		t.Errorf("Failed to parse: %v", err)
		return
	}
}

// TestBasicWithDecoder 验证解码器保留数字文本的设置。
func TestBasicWithDecoder(t *testing.T) {
	sample := []byte(`{"test":{"int":10, "float":6.66}}`)
	dec := json.NewDecoder(bytes.NewReader(sample))
	dec.UseNumber()

	val, err := ParseJSONDecoder(dec)
	if err != nil {
		t.Errorf("Failed to parse: %v", err)
		return
	}

	checkNumber := func(path string, expectedVal json.Number) {
		data := val.Path(path).Data()
		asNumber, isNumber := data.(json.Number)
		testcheck.Checkf(t, isNumber, "Failed to parse using decoder UseNumber policy")
		if expectedVal != asNumber {
			t.Errorf("Expected[%s] but got [%s]", expectedVal, asNumber)
		}
	}

	checkNumber("test.int", "10")
	checkNumber("test.float", "6.66")
}

// TestFailureWithDecoder 验证无效输入返回解码错误。
func TestFailureWithDecoder(t *testing.T) {
	sample := []byte(`{"test":{" "invalidCrap":.66}}`)
	dec := json.NewDecoder(bytes.NewReader(sample))

	_, err := ParseJSONDecoder(dec)
	testcheck.Requiref(t, err != nil, "Expected parsing error")
}

// TestDeletes 验证嵌套对象删除和缺失键错误。
func TestDeletes(t *testing.T) {
	c := 核验{t}
	jsonParsed, _ := ParseJSON([]byte(`{
		"outter":{
			"inner":{
				"value1":10,
				"value2":22,
				"value3":32
			},
			"alsoInner":{
				"value1":20,
				"value2":42,
				"value3":92
			},
			"another":{
				"value1":null,
				"value2":null,
				"value3":null
			}
		}
	}`))

	c.成功(jsonParsed.Delete("outter", "inner", "value2"))
	c.失败(jsonParsed.Delete("outter", "inner", "value4"))
	c.成功(jsonParsed.Delete("outter", "another", "value1"))
	c.失败(jsonParsed.Delete("outter", "another", "value4"))
	c.成功(jsonParsed.DeleteP("outter.alsoInner.value1"))
	c.失败(jsonParsed.DeleteP("outter.alsoInner.value4"))
	c.成功(jsonParsed.DeleteP("outter.another.value2"))
	c.失败(jsonParsed.Delete("outter.another.value4"))

	expected := `{"outter":{"alsoInner":{"value2":42,"value3":92},"another":{"value3":null},"inner":{"value1":10,"value3":32}}}`
	c.等于(jsonParsed.String(), expected)
}

// TestDeletesWithArrays 核对嵌套数组内的元素和字段删除。
func TestDeletesWithArrays(t *testing.T) {
	rawJSON := `{
		"outter":[
			{
				"foo":{
					"value1":10,
					"value2":22,
					"value3":32
				},
				"bar": [
					20,
					42,
					92
				]
			},
			{
				"baz":{
					"value1":null,
					"value2":null,
					"value3":null
				}
			}
		]
	}`

	for _, tc := range []struct {
		path []string
		want string
	}{
		{[]string{"outter", "1", "baz", "value1"}, `{"outter":[{"bar":[20,42,92],"foo":{"value1":10,"value2":22,"value3":32}},{"baz":{"value2":null,"value3":null}}]}`},
		{[]string{"outter", "1", "baz"}, `{"outter":[{"bar":[20,42,92],"foo":{"value1":10,"value2":22,"value3":32}},{}]}`},
		{[]string{"outter", "1"}, `{"outter":[{"bar":[20,42,92],"foo":{"value1":10,"value2":22,"value3":32}}]}`},
		{[]string{"outter", "0", "bar", "0"}, `{"outter":[{"bar":[42,92],"foo":{"value1":10,"value2":22,"value3":32}},{"baz":{"value1":null,"value2":null,"value3":null}}]}`},
		{[]string{"outter", "0", "bar", "1"}, `{"outter":[{"bar":[20,92],"foo":{"value1":10,"value2":22,"value3":32}},{"baz":{"value1":null,"value2":null,"value3":null}}]}`},
		{[]string{"outter", "0", "bar", "2"}, `{"outter":[{"bar":[20,42],"foo":{"value1":10,"value2":22,"value3":32}},{"baz":{"value1":null,"value2":null,"value3":null}}]}`},
	} {
		t.Run(strings.Join(tc.path, "."), func(t *testing.T) {
			c := 核验{t}
			root := c.节点(ParseJSON([]byte(rawJSON)))
			c.成功(root.Delete(tc.path...))
			c.等于(root.String(), tc.want)
		})
	}
}

// TestExamples 核对多级对象与含点键的查询。
func TestExamples(t *testing.T) {
	c := 核验{t}
	jsonParsed := c.节点(ParseJSON([]byte(`{
	"outter":{
		"inner":{
			"value1":10,
			"value2":22
		},
		"contains.dots.in.key":{
			"value1":11
		},
		"contains~tildes~in~key":{
			"value1":12
		},
		"alsoInner":{
			"value1":20,
			"array1":[
				30, 40
			]
		}
	}
}`)))

	c.等于(jsonParsed.Path("outter.inner.value1").Data(), 10.0)
	c.等于(jsonParsed.Path("outter.contains~1dots~1in~1key.value1").Data(), 11.0)
	c.等于(jsonParsed.Path("outter.contains~0tildes~0in~0key.value1").Data(), 12.0)
	c.等于(jsonParsed.Search("outter", "inner", "value1").Data(), 10.0)
	c.等于(c.节点(jsonParsed.JSONPointer("/outter/alsoInner/array1/1")).Data(), 40.0)
	c.等于(jsonParsed.Path("does.not.exist").Data(), nil)

	jsonParsed = c.节点(ParseJSON([]byte(`{"array":[ "first", "second", "third" ]}`)))

	expected := []string{"first", "second", "third"}

	children := jsonParsed.S("array").Children()
	c.等于(len(children), len(expected))
	for i, child := range children {
		c.等于(child.Data(), expected[i])
	}
}

// TestSetAppendArray 对照数组设置和追加后的完整结构。
func TestSetAppendArray(t *testing.T) {
	c := 核验{t}
	content := []byte(`{
	"nested": {
		"source": [
			"foo", "bar"
		]
	}
}`)

	gObj := c.节点(ParseJSON(content))
	c.节点(gObj.Set("baz", "nested", "source", "-"))
	exp := `{"nested":{"source":["foo","bar","baz"]}}`
	c.等于(gObj.String(), exp)
}

// TestExamples2 验证逐级创建、写入和序列化对象。
func TestExamples2(t *testing.T) {
	c := 核验{t}
	jsonObj := New()
	c.节点(jsonObj.Set(10, "outter", "inner", "value"))
	c.节点(jsonObj.SetP(20, "outter.inner.value2"))
	c.节点(jsonObj.Set(30, "outter", "inner2", "value3"))
	c.等于(jsonObj.String(), `{"outter":{"inner":{"value":10,"value2":20},"inner2":{"value3":30}}}`)

	jsonObj = Wrap(map[string]any{})
	c.节点(jsonObj.Array("array"))
	for _, n := range []int{10, 20, 30} {
		c.成功(jsonObj.ArrayAppend(n, "array"))
	}
	expected := `{
      "array": [
        10,
        20,
        30
      ]
    }`
	result := jsonObj.StringIndent("    ", "  ")
	testcheck.Checkf(t, result == expected, "Non matched output: %v != %v", expected, result)
}

// TestExamples3 核对数组创建、追加和移除的顺序。
func TestExamples3(t *testing.T) {
	jsonObj := New()

	jsonObj.ArrayP("foo.array")

	jsonObj.ArrayAppend(10, "foo", "array")
	jsonObj.ArrayAppend(20, "foo", "array")
	jsonObj.ArrayAppend(30, "foo", "array")

	result := jsonObj.String()
	expected := `{"foo":{"array":[10,20,30]}}`

	testcheck.Checkf(t, result == expected, "Non matched output: %v != %v", result, expected)
}

// checkArrayConcat 核对按不同顺序拼接标量和切片得到的完整 JSON。
func checkArrayConcat(t *testing.T, concat func(*Container, any) error) {
	t.Helper()
	const want = `{"foo":{"array":[10,20,30]}}`
	tests := [][]any{
		{10, []any{20, 30}},
		{[]any{10, 20}, 30},
		{[]any{10}, []any{20}, []any{30}},
	}

	for _, inputs := range tests {
		jsonObj := New()
		if _, err := jsonObj.ArrayP("foo.array"); err != nil {
			t.Fatalf("准备拼接 %v 时创建数组失败 %v", inputs, err)
		}
		for _, input := range inputs {
			if err := concat(jsonObj, input); err != nil {
				t.Fatalf("依次拼接 %v 时，追加 %v 失败 %v", inputs, input, err)
			}
		}
		if got := jsonObj.String(); got != want {
			t.Errorf("依次拼接 %v 得到 %s，期望 %s", inputs, got, want)
		}
	}
}

// TestArrayConcat 核对分段路径下的标量追加和切片展开。
func TestArrayConcat(t *testing.T) {
	checkArrayConcat(t, func(jsonObj *Container, input any) error {
		return jsonObj.ArrayConcat(input, "foo", "array")
	})
}

// TestArrayConcatP 核对点分路径的数组拼接规则。
func TestArrayConcatP(t *testing.T) {
	checkArrayConcat(t, func(jsonObj *Container, input any) error {
		return jsonObj.ArrayConcatP(input, "foo.array")
	})
}

// TestDotNotation 验证点分路径能定位嵌套值。
func TestDotNotation(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{"test":{"inner":{"value":10}},"test2":20}`)

	val := c.节点(ParseJSON(sample))

	c.等于(val.Path("test.inner.value").Data(), 10.0)
}

// TestModify 验证写入后可读取新的字段值。
func TestModify(t *testing.T) {
	c := 核验{t}
	val := c.节点(ParseJSON([]byte(`{"test":{"value":10},"test2":20}`)))
	c.节点(val.S("test").Set(45.0, "value"))
	c.等于(val.Search("test", "value").Data(), 45.0)
	c.等于(val.String(), `{"test":{"value":45},"test2":20}`)
	c.等于(val.Search("test").String(), `{"value":45}`)
}

// TestChildren 核对子节点数量及遍历结果。
func TestChildren(t *testing.T) {
	c := 核验{t}
	root := c.节点(ParseJSON([]byte(`{"objectOne":{}, "objectTwo":{}, "objectThree":{}}`)))
	for _, node := range root.Children() {
		c.节点(node.Set("hello world", "child"))
	}
	c.等于(root.String(), `{"objectOne":{"child":"hello world"},"objectThree":{"child":"hello world"},"objectTwo":{"child":"hello world"}}`)

	src := c.节点(ParseJSON([]byte(`{"values":[{"objectOne":{}},{"objectTwo":{}},{"objectThree":{}}]}`)))
	dst := c.节点(ParseJSON([]byte(`{"values":[]}`)))
	for _, tc := range []struct {
		root *Container
		want int
	}{{src, 3}, {dst, 0}} {
		count, err := tc.root.ArrayCount("values")
		c.成功(err)
		c.等于(count, tc.want)
	}
	_, err := dst.ArrayCount("valuesNOTREAL")
	c.失败(err)
	for _, node := range src.S("values").Children() {
		c.节点(node.Set("hello world", "child"))
		c.成功(dst.ArrayAppend(node.Data(), "values"))
	}
	want := `{"values":[{"child":"hello world","objectOne":{}},{"child":"hello world","objectTwo":{}},{"child":"hello world","objectThree":{}}]}`
	c.等于(src.String(), want)
	c.等于(dst.String(), want)
}

// TestChildrenMap 验证子对象按原键名索引。
func TestChildrenMap(t *testing.T) {
	c := 核验{t}
	root := c.节点(ParseJSON([]byte(`{"objectOne":{"num":1}, "objectTwo":{"num":2}, "objectThree":{"num":3}}`)))
	objects := root.ChildrenMap()
	c.等于(len(objects), 3)
	for i, key := range []string{"objectOne", "objectTwo", "objectThree"} {
		c.等于(objects[key].S("num").Data(), float64(i+1))
	}
	c.节点(objects["objectOne"].Set(500, "num"))
	c.等于(root.Path("objectOne.num").Data(), 500)
}

// TestNestedAnonymousArrays 验证多层数组按下标定位。
func TestNestedAnonymousArrays(t *testing.T) {
	c := 核验{t}
	root := c.节点(ParseJSON([]byte(`{"array":[[1,2,3],[4,5,6],[7,8,9],[{"test":50}]]}`)))
	row := root.S("array").Index(0).Children()
	c.等于(len(row), 3)
	for i, child := range row {
		c.等于(child.Data(), float64(i+1))
	}
	c.等于(root.Path("array").Index(1).Index(1).Data(), 5.0)
	c.等于(root.Path("array").Index(3).Index(0).S("test").Data(), 50.0)
	c.节点(root.Path("array").Index(3).Index(0).Set(200, "test"))
	c.等于(root.Path("array").Index(3).Index(0).S("test").Data(), 200)
}

// TestArrays 验证对象中的数组查询和增删操作。
func TestArrays(t *testing.T) {
	c := 核验{t}
	languages := c.节点(ParseJSON([]byte(`{"languages":{"english":{"places":0},"french":{"places":["france","belgium"]}}}`)))
	root := c.节点(ParseJSON([]byte(`{"places":["great_britain","united_states_of_america","the_world"]}`)))
	values := root.Search("places").Data()
	c.节点(languages.Path("languages.english").Set(values, "places"))
	c.等于(languages.Search("languages", "english", "places").Data(), []any{"great_britain", "united_states_of_america", "the_world"})
	for range 3 {
		c.成功(root.ArrayRemove(0, "places"))
	}
	for range 3 {
		c.成功(root.ArrayAppend(map[string]any{}, "places"))
	}
	for i := range 3 {
		obj := c.节点(root.ArrayElement(i, "places"))
		field := c.节点(obj.Object(fmt.Sprintf("object%v", i)))
		c.节点(field.Set(float64(i), "index"))
	}
	children := root.S("places").Children()
	c.等于(len(children), 3)
	for i, obj := range children {
		c.等于(obj.S(fmt.Sprintf("object%v", i)).S("index").Data(), float64(i))
	}
	c.成功(root.ArrayRemove(1, "places"))
	c.等于(root.String(), `{"places":[{"object0":{"index":0}},{"object2":{"index":2}}]}`)
}

// TestArraysTwo 验证嵌套数组的定长创建、越界错误和逐项读写。
func TestArraysTwo(t *testing.T) {
	want := [...][2]int{
		{10, 11},
		{12, 13},
		{14, 15},
		{16, 17},
	}

	json1 := New()
	test1, err := json1.ArrayOfSize(len(want), "test1")
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range want {
		if _, err := test1.ArrayOfSizeI(len(row), i); err != nil {
			t.Fatalf("创建第 %d 行失败 %v", i, err)
		}
	}
	if _, err := test1.ArrayOfSizeI(len(want[0]), len(want)); err != ErrOutOfBounds {
		t.Errorf("创建越界下标 %d，得到 %v，期望 %v", len(want), err, ErrOutOfBounds)
	}

	for i, row := range want {
		for j, value := range row {
			if _, err := json1.S("test1").Index(i).SetIndex(value, j); err != nil {
				t.Fatalf("写入 [%d][%d] 失败 %v", i, j, err)
			}
		}
	}

	for i, row := range want {
		for j, value := range row {
			if got := json1.S("test1").Index(i).Index(j).Data(); got != value {
				t.Errorf("test1[%d][%d] 得到 %T(%v)，期望 %d", i, j, got, got, value)
			}
		}
	}
}

// TestArraysThree 验证点分路径创建数组和按下标写入。
func TestArraysThree(t *testing.T) {
	c := 核验{t}
	root := New()
	a := c.节点(root.ArrayOfSizeP(1, "test1.test2"))
	c.节点(a.SetIndex(10, 0))
	c.等于(root.S("test1", "test2").Index(0).Data(), 10)
}

// TestSetJSONPointer 对照指针写入后的 JSON 结构。
func TestSetJSONPointer(t *testing.T) {
	for _, tc := range []struct{ pointer, input, want string }{
		{"/foo/bar", `{"foo":{"bar":"baz"}}`, `{"foo":{"bar":"qux"}}`},
		{"/foo/2", `{"foo":["bar","ignored","baz"]}`, `{"foo":["bar","ignored","qux"]}`},
		{"/foo/2/bar", `{"foo":["bar","ignored",{"bar":"baz"}]}`, `{"foo":["bar","ignored",{"bar":"qux"}]}`},
	} {
		t.Run(tc.pointer, func(t *testing.T) {
			c := 核验{t}
			root := c.节点(ParseJSON([]byte(tc.input)))
			c.节点(root.SetJSONPointer("qux", tc.pointer))
			c.等于(root.String(), tc.want)
		})
	}
}

// TestArrayReplace 验证向标量追加时保留原值。
func TestArrayReplace(t *testing.T) {
	c := 核验{t}
	root := New()
	c.节点(root.Set(1, "first"))
	c.成功(root.ArrayAppend(2, "first"))
	c.成功(root.ArrayAppend(3, "second"))
	c.等于(root.String(), `{"first":[1,2],"second":[3]}`)
}

// TestArraysRoot 验证根数组可直接读取和修改。
func TestArraysRoot(t *testing.T) {
	c := 核验{t}
	val := c.节点(ParseJSON([]byte(`["test1"]`)))
	c.成功(val.ArrayAppend("test2"))
	c.成功(val.ArrayAppend("test3"))
	obj := c.节点(val.ObjectI(2))
	c.节点(obj.Set("bar", "foo"))
	c.等于(val.String(), `["test1","test2",{"foo":"bar"}]`)
}

// TestLargeSample 对照多层对象的查询与编码。
func TestLargeSample(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{
		"test":{
			"innerTest":{
				"value":10,
				"value2":22,
				"value3":{
					"moreValue":45
				}
			}
		},
		"test2":20
	}`)

	val := c.节点(ParseJSON(sample))

	c.等于(val.Search("test", "innerTest", "value3", "moreValue").Data(), 45.0)
}

// TestShorthand 验证 S 简写的路径查询。
func TestShorthand(t *testing.T) {
	c := 核验{t}
	root := c.节点(ParseJSON([]byte(`{
   "outter":{"inner":{"value":5,"value2":10,"value3":11},"inner2":{}},
   "outter2":{"inner":0}
 }`)))
	missing := root.S("outter").S("doesntexist").S("alsodoesntexist").S("inner").S("value").Data()
	c.等于(missing, nil)
	c.等于(root.S("outter").S("inner").S("value2").Data(), 10.0)
	c.节点(root.S("outter2").Set(root.S("outter").S("inner").Data(), "inner"))

	// 两条路径持有同一对象，从第一条路径修改后，第二条路径也应读到新值。
	check := func(n int) {
		t.Helper()
		inner := fmt.Sprintf(`{"value":%d,"value2":10,"value3":11}`, n)
		c.等于(root.String(), `{"outter":{"inner":`+inner+`,"inner2":{}},"outter2":{"inner":`+inner+`}}`)
	}
	check(5)
	c.节点(root.S("outter").S("inner").Set(6, "value"))
	check(6)
}

// TestInvalid 验证解析拒绝错误和多余的 JSON 内容。
func TestInvalid(t *testing.T) {
	c := 核验{t}
	invalidJSONSamples := []string{
		`{dfads"`,
		``,
		"{}\n{}",
	}

	for _, sample := range invalidJSONSamples {
		if _, err := ParseJSON([]byte(sample)); err == nil {
			t.Errorf("parsing invalid JSON '%v' did not return error", sample)
		}
	}

	if _, err := ParseJSON(nil); err == nil {
		t.Errorf("parsing nil did not return error")
	}

	validObj := c.节点(ParseJSON([]byte(`{}`)))

	invalidStr := validObj.S("Doesn't exist").String()
	testcheck.Checkf(t, invalidStr == "null", "expected 'null', received: %v", invalidStr)
}

// TestCreation 核对逐层新建对象和子节点后的结构。
func TestCreation(t *testing.T) {
	c := 核验{t}
	root := c.节点(ParseJSON([]byte(`{}`)))
	inner := c.节点(root.ObjectP("test.inner"))
	c.节点(inner.Set(10, "first"))
	c.节点(inner.Set(20, "second"))
	c.节点(inner.Array("array"))
	for _, v := range []any{"first element of the array", 2, "three"} {
		c.成功(inner.ArrayAppend(v, "array"))
	}
	c.等于(root.String(), `{"test":{"inner":{"array":["first element of the array",2,"three"],"first":10,"second":20}}}`)
}

type outterJSON struct {
	FirstInner  innerJSON
	SecondInner innerJSON
	ThirdInner  innerJSON
}

type innerJSON struct {
	NumberType float64
	StringType string
}

type jsonStructure struct {
	FirstOutter  outterJSON
	SecondOutter outterJSON
}

var jsonContent = []byte(`{
	"firstOutter":{
		"firstInner":{
			"numberType":11,
			"stringType":"hello world, first first"
		},
		"secondInner":{
			"numberType":12,
			"stringType":"hello world, first second"
		},
		"thirdInner":{
			"numberType":13,
			"stringType":"hello world, first third"
		}
	},
	"secondOutter":{
		"firstInner":{
			"numberType":21,
			"stringType":"hello world, second first"
		},
		"secondInner":{
			"numberType":22,
			"stringType":"hello world, second second"
		},
		"thirdInner":{
			"numberType":23,
			"stringType":"hello world, second third"
		}
	}
}`)

/*
Simple use case, compares unmarshalling declared structs vs dynamically searching for
the equivalent hierarchy. Hopefully we won't see too great a performance drop from the
dynamic approach.
*/

// BenchmarkStatic 计量将固定样本解码为结构体并读取字段的开销。
func BenchmarkStatic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var jsonObj jsonStructure
		json.Unmarshal(jsonContent, &jsonObj)

		if val := jsonObj.FirstOutter.SecondInner.NumberType; val != 12 {
			b.Errorf("Wrong value of FirstOutter.SecondInner.NumberType: %v\n", val)
		}
		expected := "hello world, first second"
		if val := jsonObj.FirstOutter.SecondInner.StringType; val != expected {
			b.Errorf("Wrong value of FirstOutter.SecondInner.StringType: %v\n", val)
		}
		if val := jsonObj.SecondOutter.ThirdInner.NumberType; val != 23 {
			b.Errorf("Wrong value of SecondOutter.ThirdInner.NumberType: %v\n", val)
		}
		expected = "hello world, second second"
		if val := jsonObj.SecondOutter.SecondInner.StringType; val != expected {
			b.Errorf("Wrong value of SecondOutter.SecondInner.StringType: %v\n", val)
		}
	}
}

// BenchmarkDynamic 计量动态容器解析同一样本并读取字段的开销。
func BenchmarkDynamic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		jsonObj, err := ParseJSON(jsonContent)
		if err != nil {
			b.Errorf("Error parsing json: %v\n", err)
		}

		FOSI := jsonObj.S("firstOutter", "secondInner")
		SOSI := jsonObj.S("secondOutter", "secondInner")
		SOTI := jsonObj.S("secondOutter", "thirdInner")

		if val := FOSI.S("numberType").Data().(float64); val != 12 {
			b.Errorf("Wrong value of FirstOutter.SecondInner.NumberType: %v\n", val)
		}
		expected := "hello world, first second"
		if val := FOSI.S("stringType").Data().(string); val != expected {
			b.Errorf("Wrong value of FirstOutter.SecondInner.StringType: %v\n", val)
		}
		if val := SOTI.S("numberType").Data().(float64); val != 23 {
			b.Errorf("Wrong value of SecondOutter.ThirdInner.NumberType: %v\n", val)
		}
		expected = "hello world, second second"
		if val := SOSI.S("stringType").Data().(string); val != expected {
			b.Errorf("Wrong value of SecondOutter.SecondInner.StringType: %v\n", val)
		}
	}
}

// TestBadIndexes 核对数组越界和无效下标错误。
func TestBadIndexes(t *testing.T) {
	jsonObj, err := ParseJSON([]byte(`{"array":[1,2,3]}`))
	if err != nil {
		t.Error(err)
	}
	if act := jsonObj.Index(0).Data(); nil != act {
		t.Errorf("Unexpected value returned: %v != %v", nil, act)
	}
	if act := jsonObj.S("array").Index(4).Data(); nil != act {
		t.Errorf("Unexpected value returned: %v != %v", nil, act)
	}
}

// TestNilSet 验证初始值为 nil 时也能创建对象字段。
func TestNilSet(t *testing.T) {
	obj := Container{nil}
	if _, err := obj.Set("bar", "foo"); err != nil {
		t.Error(err)
	}
	if _, err := obj.Set("new", "foo", "bar"); err != ErrPathCollision {
		t.Errorf("Expected ErrPathCollision: %v, %s", err, obj.Data())
	}
	if _, err := obj.SetIndex("new", 0); err != ErrNotArray {
		t.Errorf("Expected ErrNotArray: %v, %s", err, obj.Data())
	}
}

// TestLargeSampleWithHtmlEscape 核对 HTML 特殊字符的转义配置。
func TestLargeSampleWithHtmlEscape(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{
	"test": {
		"innerTest": {
			"value": 10,
			"value2": "<title>Title</title>",
			"value3": {
				"moreValue": 45
			}
		}
	},
	"test2": 20
}`)

	sampleWithHTMLEscape := []byte(`{
	"test": {
		"innerTest": {
			"value": 10,
			"value2": "\u003ctitle\u003eTitle\u003c/title\u003e",
			"value3": {
				"moreValue": 45
			}
		}
	},
	"test2": 20
}`)

	val := c.节点(ParseJSON(sample))

	c.等于(val.EncodeJSON(EncodeOptIndent("", "\t")), sample)
	c.等于(val.EncodeJSON(EncodeOptHTMLEscape(true), EncodeOptIndent("", "\t")), sampleWithHTMLEscape)
}

// TestMergeCases 按输入和预期结果核对对象递归合并。
func TestMergeCases(t *testing.T) {
	type testCase struct {
		first    string
		second   string
		expected string
	}

	testCases := []testCase{
		{
			first:    `{"outter":{"value1":"one"}}`,
			second:   `{"outter":{"inner":{"value3": "threre"}},"outter2":{"value2": "two"}}`,
			expected: `{"outter":{"inner":{"value3":"threre"},"value1":"one"},"outter2":{"value2":"two"}}`,
		},
		{
			first:    `{"outter":["first"]}`,
			second:   `{"outter":["second"]}`,
			expected: `{"outter":["first","second"]}`,
		},
		{
			first:    `{"outter":["first",{"inner":"second"}]}`,
			second:   `{"outter":["third"]}`,
			expected: `{"outter":["first",{"inner":"second"},"third"]}`,
		},
		{
			first:    `{"outter":["first",{"inner":"second"}]}`,
			second:   `{"outter":"third"}`,
			expected: `{"outter":["first",{"inner":"second"},"third"]}`,
		},
		{
			first:    `{"outter":"first"}`,
			second:   `{"outter":"second"}`,
			expected: `{"outter":["first","second"]}`,
		},
		{
			first:    `{"outter":{"inner":"first"}}`,
			second:   `{"outter":{"inner":"second"}}`,
			expected: `{"outter":{"inner":["first","second"]}}`,
		},
		{
			first:    `{"outter":{"inner":"first"}}`,
			second:   `{"outter":"second"}`,
			expected: `{"outter":[{"inner":"first"},"second"]}`,
		},
		{
			first:    `{"outter":{"inner":"second"}}`,
			second:   `{"outter":{"inner":{"inner2":"first"}}}`,
			expected: `{"outter":{"inner":["second",{"inner2":"first"}]}}`,
		},
		{
			first:    `{"outter":{"inner":["second"]}}`,
			second:   `{"outter":{"inner":{"inner2":"first"}}}`,
			expected: `{"outter":{"inner":["second",{"inner2":"first"}]}}`,
		},
		{
			first:    `{"outter":"second"}`,
			second:   `{"outter":{"inner":"first"}}`,
			expected: `{"outter":["second",{"inner":"first"}]}`,
		},
		{
			first:    `{"outter":"first"}`,
			second:   `{"outter":["second"]}`,
			expected: `{"outter":["first","second"]}`,
		},
	}

	for i, test := range testCases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			c := 核验{t}
			dst := c.节点(ParseJSON([]byte(test.first)))
			src := c.节点(ParseJSON([]byte(test.second)))
			c.成功(dst.Merge(src))
			c.等于(dst.String(), test.expected)
		})
	}
}

// TestMarshalsJSON 验证标准库对容器的 JSON 序列化。
func TestMarshalsJSON(t *testing.T) {
	c := 核验{t}
	sample := []byte(`{"test":{"value":10},"test2":20}`)

	val := c.节点(ParseJSON(sample))

	marshaled, err := json.Marshal(val)
	c.成功(err)
	c.等于(marshaled, sample)
}
