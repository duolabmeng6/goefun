package pinyin

import (
	"reflect"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestE取所有发音 验证首字、多音字和空输入。
func TestE取所有发音(t *testing.T) {
	处理类 := E拼音处理类{}

	测试用例 := []struct {
		名称      string
		欲取拼音的文本 string
		包含声调    bool
		期望结果    []string
	}{
		{"单字无声调", "中", false, []string{"zhong", "zhong"}},
		{"单字有声调", "中", true, []string{"zhōng", "zhòng"}},
		{"多字取首字", "中国", false, []string{"zhong", "zhong"}},
		{"首字母无读音", "A-中国", false, []string{}},
		{"无效首字节", "\xff中国", true, []string{}},
		{"空字符串", "", false, []string{}},
	}

	for _, 用例 := range 测试用例 {
		t.Run(用例.名称, func(t *testing.T) {
			结果 := 处理类.E取所有发音(用例.欲取拼音的文本, 用例.包含声调)
			testcheck.Checkf(t, reflect.DeepEqual(结果, 用例.期望结果), "期望 %v, 得到 %v", 用例.期望结果, 结果)
		})
	}
}

// TestE取拼音 核对是否标注声调和是否列出多个读音。
func TestE取拼音(t *testing.T) {
	测试用例 := []struct {
		名称      string
		欲取拼音的文本 string
		包含声调    bool
		启用多音字   bool
		期望结果    [][]string
	}{
		{"无声调无多音字", "中国", false, false, [][]string{{"zhong"}, {"guo"}}},
		{"有声调无多音字", "中国", true, false, [][]string{{"zhōng"}, {"guó"}}},
		{"有声调有多音字", "中国", true, true, [][]string{{"zhōng", "zhòng"}, {"guó"}}},
	}

	for _, 用例 := range 测试用例 {
		t.Run(用例.名称, func(t *testing.T) {
			结果 := E取拼音(用例.欲取拼音的文本, 用例.包含声调, 用例.启用多音字)
			testcheck.Checkf(t, reflect.DeepEqual(结果, 用例.期望结果), "期望 %v, 得到 %v", 用例.期望结果, 结果)
		})
	}
}

// TestE取首拼 校验连续汉字的首字母。
func TestE取首拼(t *testing.T) {
	测试用例 := []struct {
		名称      string
		欲取拼音的文本 string
		启用多音字   bool
		期望结果    [][]string
	}{
		{"无多音字", "中国人", false, [][]string{{"z"}, {"g"}, {"r"}}},
		{"有多音字", "行", true, [][]string{{"x", "h", "h", "x", "h"}}},
		{"跳过标点", "你！", false, [][]string{{"n"}}},
	}

	for _, 用例 := range 测试用例 {
		t.Run(用例.名称, func(t *testing.T) {
			结果 := E取首拼(用例.欲取拼音的文本, 用例.启用多音字)
			testcheck.Checkf(t, reflect.DeepEqual(结果, 用例.期望结果), "期望 %v, 得到 %v", 用例.期望结果, 结果)
		})
	}
}
