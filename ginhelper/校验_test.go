package ginhelper_test

import (
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v3/ginhelper"
	"github.com/gin-gonic/gin"
)

// Test校验规则 对照单字段规则的成功与失败边界，特别保留字符计数、空值和旧格式。
func Test校验规则(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?other=abc", nil)
	for _, tc := range []struct{ rule, pass, fail string }{
		{"required", " ", ""},
		{"integer", "-42", "2.5"},
		{"float", "1e2", "1%"},
		{"boolean", "ON", "maybe"},
		{"between:0.1,2.5", "2.5", "2.6"},
		{"min:0", "0", "-0.1"},
		{"max:3", "2.5", "abc"},
		{"length:2,4", "甲🌏", "甲"},
		{"min-length:2", "e\u0301", "é"},
		{"max-length:2", "中文", "中英文"},
		{"size:1", "🌏", ""},
		{"in:a, b", "b", "B"},
		{"ci|not-in:a,b", "c", "B"},
		{"regex:^(甲|乙):", "乙:1", "丙:1"},
		{"not-regex:0|1", "2", "1"},
		{"array", "[1]", " [1] "},
		{"json", "true", "{"},
		{"array|foreach|integer", `["1",2]`, `[1,"x"]`},
		{"foreach|required", "[]", "[null]"},
		{"date", "2024-02-31", "2024-1-1"},
		{"date-format:Y-m-d", "2024-02-29", "2023-02-29"},
		{"date-format:Y年n月j日", "2025年9月2日", "2025年9月31日"},
		{"datetime", "2024-01-01 11:11:11", "2024-01-01"},
		{"after:other", "2024-01-01", "bad"},
		{"after-equal:other", "bad", "00:00:00"},
		{"before:other", "00:00:00", "bad"},
		{"before-equal:other", "bad", "2024-01-01"},
		{"required-if:other,", "abc", ""},
		{"required-unless:other,abc", "abc", ""},
		{"required-without:other", "abc", ""},
		{"required-without-all:other,x", "abc", ""},
		{"email", "go@example.org", "go+test@example.org"},
		{"domain", "go.example", "localhost"},
		{"url", "ftp://example.org", "example.org"},
		{"ip", "::", "256.0.0.0"},
		{"ipv4", "192.000.2.1", "192.0.2.300"},
		{"ipv6", "2001:db8::1", "::ffff:192.0.2.1"},
		{"mac", "02:00:00:00:00:01", "02:00"},
		{"passport", "A12345", "123456"},
		{"password", "abcdef", "abc de"},
		{"password2", "Abc123", "abc123"},
		{"password3", "Abc1_2", "Abc123"},
		{"phone", "13000000000", "15400000000"},
		{"phone-loose", "15400000000", "12000000000"},
		{"telephone", "010-12345678", "123"},
		{"postcode", "000001", "12345"},
		{"qq", "12345", "01234"},
		{"bank-card", "79927398713", "79927398714"},
		{"resident-id", "999999200001010003", "999999200001010004"},
	} {
		for _, input := range []string{tc.pass, tc.fail} {
			got, err := ginhelper.IVerify(c, "get.x", input, tc.rule, "")
			if got != input || (err == nil) != (input == tc.pass) {
				t.Errorf("%s(%q) = (%q, %v)", tc.rule, input, got, err)
			}
		}
	}
}

// Test校验消息 检查规则顺序、重复规则、占位符、未知规则及结构体取值的错误传播。
func Test校验消息(t *testing.T) {
	defer gin.SetMode(gin.Mode())
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?other=abc", nil)
	for _, tc := range []struct{ input, rule, messages, want string }{
		{"", "required|integer", "", "The field is required; The value `` is not an integer"},
		{"", "required|unknown", "缺少|错误", "InvalidRules: unknown"},
		{"?", "regex:[", "表达式无效", "表达式无效"},
		{"?", "not-regex:[", "", ""},
		{"中文", "length:3,4", "{value}  长度 {min} 到 {max}", "中文 长度 3 到 4"},
		{"z", "between:1.20,3.40", "{min}/{max}/{pattern}", "1.2/3.4/1.20,3.40"},
		{"a", "integer|integer", "甲|乙", "乙; 乙"},
		{"", "bail|required|integer", "|必填|整数", "必填"},
		{`["甲","乙"]`, "foreach|integer", "|{value}", "乙"},
		{`["甲","乙"]`, "bail|foreach|integer", "||{value}", "甲"},
		{`[9007199254740993]`, "foreach|size:1", "|{value}", "9007199254740993"},
		{"", "required-with:other|required-with-all:other", "", ""},
		{"abc", "different:other|not-eq:other", "", ""},
		{"abc", "same:other|eq:other", "甲|乙", "甲; 乙"},
		{"2", "gt:other|gte:other|lt:other|lte:other", "A|B|C|D", "A; B; C; D"},
	} {
		got, err := ginhelper.IVerify(c, "get.x", tc.input, tc.rule, tc.messages)
		if got != tc.input || (err == nil) != (tc.want == "") || err != nil && err.Error() != tc.want {
			t.Errorf("%s(%q) = (%q, %v)，期望提示 %q", tc.rule, tc.input, got, err, tc.want)
		}
	}

	var dst struct {
		Age int `i:"get.other" rule:"integer|min:18" msg:"需要整数|年龄过小"`
	}
	err := ginhelper.Verify(c, &dst)
	result, ok := err.(interface {
		FirstRule() (string, error)
		Strings() []string
	})
	if !ok || !reflect.DeepEqual(result.Strings(), []string{"需要整数", "年龄过小"}) {
		t.Fatalf("结构体校验错误 = %v", err)
	}
	if key, first := result.FirstRule(); key != "integer" || first == nil || first.Error() != "需要整数" {
		t.Errorf("首项错误 = %q, %v", key, first)
	}
}
