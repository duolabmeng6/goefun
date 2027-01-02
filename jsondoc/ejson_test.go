package jsondoc_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/jsondoc"
)

// TestNewEJson 检查初始对象可直接写入。
func TestNewEJson(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E置值("a", 1))
	testcheck.Result(obj.E取值("a")).Require(t, 1, "路径 a")
}

// TestEJson_E加载 验证保留旧字段和拒绝不完整输入。
func TestEJson_E加载(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载(`{"x":"原值"}`))
	testcheck.NoError(t, obj.E加载(`{"y":2}`))
	testcheck.Result(obj.E取值("x")).Require(t, "原值", "路径 x")
	testcheck.Requiref(t, obj.E加载("{") != nil, "未报告 JSON 语法错误")
}

// TestEJson_E导出为JSON 检查通道等无法编码的类型。
func TestEJson_E导出为JSON(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E置值("c", make(chan int)))
	testcheck.Requiref(t, testcheck.ErrOf(obj.E导出为JSON()) != nil, "通道不应可编码")
}

// TestEJson_E置值 检查空路径和同级字段写入。
func TestEJson_E置值(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.Requiref(t, obj.E置值("", 1) != nil, "空路径未报错")
	testcheck.NoError(t, obj.E置值("user.name", "林"))
	testcheck.NoError(t, obj.E置值("user.age", 28))
	testcheck.Result(obj.E取值("user.name")).Require(t, "林", "路径 user.name")
}

// TestEJson_E取值 检查两种数组下标、越界、缺失键和错误类型。
func TestEJson_E取值(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载(`{"items":[{"n":"甲"}]}`))
	testcheck.Result(obj.E取值("items.0.n")).Require(t, "甲", "路径 items.0.n")
	testcheck.Result(obj.E取值("items[0].n")).Require(t, "甲", "路径 items[0].n")
	for _, path := range []string{"items.1", "items.x", "items.0.n.x", "missing"} {
		testcheck.Checkf(t, testcheck.ErrOf(obj.E取值(path)) != nil, "错误路径 %q 未报错", path)
	}
}

// TestEJson_E加载从env配置内容 验证字段取值和异常配置。
func TestEJson_E加载从env配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载从env配置内容("# 设置\nNAME=\"甲=乙\"\nSIZE=3"))
	testcheck.Result(obj.E取值("NAME")).Require(t, "甲=乙", "路径 NAME")

	testcheck.Requiref(t, obj.E加载从env配置内容("错误配置") != nil, "无效配置未报错")
}

// TestEJson_E加载从ini配置内容 验证字段取值和异常配置。
func TestEJson_E加载从ini配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载从ini配置内容("title=default\n[app]\nname=示例"))
	testcheck.Result(obj.E取值("app.name")).Require(t, "示例", "路径 app.name")
	testcheck.Requiref(t, testcheck.ErrOf(obj.E取值("title")) != nil, "默认节不应被导入")
	testcheck.Requiref(t, obj.E加载从ini配置内容("[broken") != nil, "无效配置未报错")
}

// TestEJson_E加载从yaml配置内容 验证字段取值和异常配置。
func TestEJson_E加载从yaml配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载从yaml配置内容("name: 示例\nchild:\n  value: 1"))
	testcheck.Result(obj.E取值("name")).Require(t, "示例", "路径 name")
	testcheck.Result(obj.E取值("child.value")).Require(t, 1, "嵌套路径")
	testcheck.Requiref(t, testcheck.ErrOf(obj.E取值("child.unknown")) != nil, "不存在的子键未报错")
	testcheck.Requiref(t, obj.E加载从yaml配置内容("[1,2]") != nil, "无效配置未报错")
}

// TestEJson_E加载从toml配置内容 验证字段取值和异常配置。
func TestEJson_E加载从toml配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	testcheck.NoError(t, obj.E加载从toml配置内容("[app]\nname=\"示例\""))
	testcheck.Result(obj.E取值("app.name")).Require(t, "示例", "路径 app.name")

	testcheck.Requiref(t, obj.E加载从toml配置内容("[broken") != nil, "无效配置未报错")
}
