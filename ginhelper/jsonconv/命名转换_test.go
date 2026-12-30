package jsonconv_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jsonconv"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestCamel2Case 分别处理连续大写字母与空串。
func TestCamel2Case(t *testing.T) {
	testcheck.Equal(t, jsonconv.Camel2Case("URL"), "u_r_l")
	testcheck.Equal(t, jsonconv.Camel2Case(""), "")
}

// TestCase2Camel 去除重复分隔符，支持空串。
func TestCase2Camel(t *testing.T) {
	testcheck.Equal(t, jsonconv.Case2Camel("user__name"), "UserName")
	testcheck.Equal(t, jsonconv.Case2Camel(""), "")
}

// TestUcfirst 仅转换开头并接受空串。
func TestUcfirst(t *testing.T) {
	testcheck.Equal(t, jsonconv.Ucfirst("testA"), "TestA")
	testcheck.Equal(t, jsonconv.Ucfirst(""), "")
}

// TestLcfirst 仅转换开头并接受空串。
func TestLcfirst(t *testing.T) {
	testcheck.Equal(t, jsonconv.Lcfirst("URL"), "uRL")
	testcheck.Equal(t, jsonconv.Lcfirst(""), "")
}

// TestJsonCamelCase_MarshalJSON 验证键名转换和不可编码值的错误。
func TestJsonCamelCase_MarshalJSON(t *testing.T) {
	v := jsonconv.JsonCamelCase{Value: map[string]string{"user_id": "idValue"}}
	b, err := v.MarshalJSON()
	testcheck.Requiref(t, err == nil && string(b) == `{"userId":"idValue"}`, "得到 %s，错误 %v", b, err)
	v.Value = make(chan int)
	if _, err = v.MarshalJSON(); err == nil {
		t.Error("应返回编码错误")
	}
}

// TestJsonSnakeCase_MarshalJSON 验证键名转换和不可编码值的错误。
func TestJsonSnakeCase_MarshalJSON(t *testing.T) {
	v := jsonconv.JsonSnakeCase{Value: map[string]string{"userId": "idValue"}}
	b, err := v.MarshalJSON()
	testcheck.Requiref(t, err == nil && string(b) == `{"user_id":"idValue"}`, "得到 %s，错误 %v", b, err)
	v.Value = make(chan int)
	if _, err = v.MarshalJSON(); err == nil {
		t.Error("应返回编码错误")
	}
}

// TestNewBuffer 新实例之间互不共享数据。
func TestNewBuffer(t *testing.T) {
	a, b := jsonconv.NewBuffer(), jsonconv.NewBuffer()
	a.Append("x")
	testcheck.Equal(t, b.Len(), 0)
}

// TestBuffer_Append 核对支持的输入和被忽略的类型。
func TestBuffer_Append(t *testing.T) {
	b := jsonconv.NewBuffer()
	testcheck.Requiref(t, b.Append(1) == b, "未返回自身")
	b.Append(int64(2)).Append(uint(3)).Append(uint64(4)).Append([]byte("-")).Append("文").Append('件').Append(true)
	testcheck.Equal(t, b.String(), "1234-文件")
}
