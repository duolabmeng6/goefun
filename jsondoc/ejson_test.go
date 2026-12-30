package jsondoc_test

import (
	"testing"

	"github.com/duolabmeng6/goefun/v2/jsondoc"
)

// TestNewEJson 检查初始对象可直接写入。
func TestNewEJson(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E置值("a", 1); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("a"); err != nil || got != 1 {
		t.Fatalf("路径 a 得到 %v，错误 %v", got, err)
	}
}

// TestEJson_E加载 验证保留旧字段和拒绝不完整输入。
func TestEJson_E加载(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载(`{"x":"原值"}`); err != nil {
		t.Fatal(err)
	}
	if err := obj.E加载(`{"y":2}`); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("x"); err != nil || got != "原值" {
		t.Fatalf("路径 x 得到 %v，错误 %v", got, err)
	}
	if err := obj.E加载("{"); err == nil {
		t.Fatal("未报告 JSON 语法错误")
	}
}

// TestEJson_E导出为JSON 检查通道等无法编码的类型。
func TestEJson_E导出为JSON(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E置值("c", make(chan int)); err != nil {
		t.Fatal(err)
	}
	if _, err := obj.E导出为JSON(); err == nil {
		t.Fatal("通道不应可编码")
	}
}

// TestEJson_E置值 检查空路径和同级字段写入。
func TestEJson_E置值(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E置值("", 1); err == nil {
		t.Fatal("空路径未报错")
	}
	if err := obj.E置值("user.name", "林"); err != nil {
		t.Fatal(err)
	}
	if err := obj.E置值("user.age", 28); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("user.name"); err != nil || got != "林" {
		t.Fatalf("路径 user.name 得到 %v，错误 %v", got, err)
	}
}

// TestEJson_E取值 检查两种数组下标、越界、缺失键和错误类型。
func TestEJson_E取值(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载(`{"items":[{"n":"甲"}]}`); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("items.0.n"); err != nil || got != "甲" {
		t.Fatalf("路径 items.0.n 得到 %v，错误 %v", got, err)
	}
	if got, err := obj.E取值("items[0].n"); err != nil || got != "甲" {
		t.Fatalf("路径 items[0].n 得到 %v，错误 %v", got, err)
	}
	for _, path := range []string{"items.1", "items.x", "items.0.n.x", "missing"} {
		if _, err := obj.E取值(path); err == nil {
			t.Errorf("错误路径 %q 未报错", path)
		}
	}
}

// TestEJson_E加载从env配置内容 验证字段取值和异常配置。
func TestEJson_E加载从env配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从env配置内容("# 设置\nNAME=\"甲=乙\"\nSIZE=3"); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("NAME"); err != nil || got != "甲=乙" {
		t.Fatalf("路径 NAME 得到 %v，错误 %v", got, err)
	}

	if err := obj.E加载从env配置内容("错误配置"); err == nil {
		t.Fatal("无效配置未报错")
	}
}

// TestEJson_E加载从ini配置内容 验证字段取值和异常配置。
func TestEJson_E加载从ini配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从ini配置内容("title=default\n[app]\nname=示例"); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("app.name"); err != nil || got != "示例" {
		t.Fatalf("路径 app.name 得到 %v，错误 %v", got, err)
	}
	if _, err := obj.E取值("title"); err == nil {
		t.Fatal("默认节不应被导入")
	}
	if err := obj.E加载从ini配置内容("[broken"); err == nil {
		t.Fatal("无效配置未报错")
	}
}

// TestEJson_E加载从yaml配置内容 验证字段取值和异常配置。
func TestEJson_E加载从yaml配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从yaml配置内容("name: 示例\nchild:\n  value: 1"); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("name"); err != nil || got != "示例" {
		t.Fatalf("路径 name 得到 %v，错误 %v", got, err)
	}
	if got, err := obj.E取值("child.value"); err != nil || got != 1 {
		t.Fatalf("嵌套路径得到 %v，错误 %v", got, err)
	}
	if _, err := obj.E取值("child.unknown"); err == nil {
		t.Fatal("不存在的子键未报错")
	}
	if err := obj.E加载从yaml配置内容("[1,2]"); err == nil {
		t.Fatal("无效配置未报错")
	}
}

// TestEJson_E加载从toml配置内容 验证字段取值和异常配置。
func TestEJson_E加载从toml配置内容(t *testing.T) {
	obj := jsondoc.NewEJson()
	if err := obj.E加载从toml配置内容("[app]\nname=\"示例\""); err != nil {
		t.Fatal(err)
	}
	if got, err := obj.E取值("app.name"); err != nil || got != "示例" {
		t.Fatalf("路径 app.name 得到 %v，错误 %v", got, err)
	}

	if err := obj.E加载从toml配置内容("[broken"); err == nil {
		t.Fatal("无效配置未报错")
	}
}
