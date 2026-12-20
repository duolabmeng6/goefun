package jsonconv_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/ginhelper/jsonconv"
)

// TestCamel2Case 分别处理连续大写字母与空串。
func TestCamel2Case(t *testing.T) {
	if got := jsonconv.Camel2Case("URL"); got != "u_r_l" {
		t.Errorf("得到 %v，期望 %v", got, "u_r_l")
	}
	if got := jsonconv.Camel2Case(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestCase2Camel 去除重复分隔符，支持空串。
func TestCase2Camel(t *testing.T) {
	if got := jsonconv.Case2Camel("user__name"); got != "UserName" {
		t.Errorf("得到 %v，期望 %v", got, "UserName")
	}
	if got := jsonconv.Case2Camel(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestUcfirst 仅转换开头并接受空串。
func TestUcfirst(t *testing.T) {
	if got := jsonconv.Ucfirst("testA"); got != "TestA" {
		t.Errorf("得到 %v，期望 %v", got, "TestA")
	}
	if got := jsonconv.Ucfirst(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestLcfirst 仅转换开头并接受空串。
func TestLcfirst(t *testing.T) {
	if got := jsonconv.Lcfirst("URL"); got != "uRL" {
		t.Errorf("得到 %v，期望 %v", got, "uRL")
	}
	if got := jsonconv.Lcfirst(""); got != "" {
		t.Errorf("得到 %v，期望 %v", got, "")
	}
}

// TestJsonCamelCase_MarshalJSON 验证键名转换和不可编码值的错误。
func TestJsonCamelCase_MarshalJSON(t *testing.T) {
	v := jsonconv.JsonCamelCase{Value: map[string]string{"user_id": "idValue"}}
	b, err := v.MarshalJSON()
	if err != nil || string(b) != `{"userId":"idValue"}` {
		t.Fatalf("得到 %s，错误 %v", b, err)
	}
	v.Value = make(chan int)
	if _, err = v.MarshalJSON(); err == nil {
		t.Error("应返回编码错误")
	}
}

// TestJsonSnakeCase_MarshalJSON 验证键名转换和不可编码值的错误。
func TestJsonSnakeCase_MarshalJSON(t *testing.T) {
	v := jsonconv.JsonSnakeCase{Value: map[string]string{"userId": "idValue"}}
	b, err := v.MarshalJSON()
	if err != nil || string(b) != `{"user_id":"idValue"}` {
		t.Fatalf("得到 %s，错误 %v", b, err)
	}
	v.Value = make(chan int)
	if _, err = v.MarshalJSON(); err == nil {
		t.Error("应返回编码错误")
	}
}

// TestNewBuffer 新实例之间互不共享数据。
func TestNewBuffer(t *testing.T) {
	a, b := jsonconv.NewBuffer(), jsonconv.NewBuffer()
	a.Append("x")
	if got := b.Len(); got != 0 {
		t.Errorf("得到 %v，期望 %v", got, 0)
	}
}

// TestBuffer_Append 核对支持的输入和被忽略的类型。
func TestBuffer_Append(t *testing.T) {
	b := jsonconv.NewBuffer()
	if b.Append(1) != b {
		t.Fatal("未返回自身")
	}
	b.Append(int64(2)).Append(uint(3)).Append(uint64(4)).Append([]byte("-")).Append("文").Append('件').Append(true)
	if got := b.String(); got != "1234-文件" {
		t.Errorf("得到 %v，期望 %v", got, "1234-文件")
	}
}
