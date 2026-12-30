package qrcode_test

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/qrcode"
)

// TestE二维码工具类_E生成二维码 检查超出二维码容量时的错误。
func TestE二维码工具类_E生成二维码(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	if _, err := 工具.E生成二维码(strings.Repeat("x", 10000), 256, qrcode.E中级); err == nil {
		t.Fatal("没有拒绝超长内容")
	}
}

// TestE二维码工具类_E生成并保存 检查文件尺寸和错误路径。
func TestE二维码工具类_E生成并保存(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	file := filepath.Join(t.TempDir(), "qr.png")
	testcheck.NoError(t, 工具.E生成并保存("GoEfun", 256, file, qrcode.E中级))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	info, err := png.DecodeConfig(bytes.NewReader(data))
	testcheck.Requiref(t, err == nil && info.Width == 256 && info.Height == 256, "PNG 信息 %v，错误 %v", info, err)
	file = filepath.Join(t.TempDir(), "missing", "qr.png")
	if err := 工具.E生成并保存("GoEfun", 256, file, qrcode.E中级); err == nil {
		t.Fatal("无效路径未报错")
	}
}

// TestE二维码工具类_E生成并保存2 检查文件尺寸和错误路径。
func TestE二维码工具类_E生成并保存2(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	file := filepath.Join(t.TempDir(), "qr.png")
	testcheck.NoError(t, 工具.E生成并保存2("GoEfun", 256, file, color.White, color.Black, qrcode.E中级))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	info, err := png.DecodeConfig(bytes.NewReader(data))
	testcheck.Requiref(t, err == nil && info.Width == 256 && info.Height == 256, "PNG 信息 %v，错误 %v", info, err)
	file = filepath.Join(t.TempDir(), "missing", "qr.png")
	if err := 工具.E生成并保存2("GoEfun", 256, file, color.White, color.Black, qrcode.E中级); err == nil {
		t.Fatal("无效路径未报错")
	}
}

// TestE二维码类_E写出文件 检查文件尺寸和错误路径。
func TestE二维码类_E写出文件(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	file := filepath.Join(t.TempDir(), "qr.png")
	testcheck.NoError(t, 码.E写出文件(256, file))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	info, err := png.DecodeConfig(bytes.NewReader(data))
	testcheck.Requiref(t, err == nil && info.Width == 256 && info.Height == 256, "PNG 信息 %v，错误 %v", info, err)
	file = filepath.Join(t.TempDir(), "missing", "qr.png")
	if err := 码.E写出文件(256, file); err == nil {
		t.Fatal("无效路径未报错")
	}
}

// TestE二维码工具类_E识别二维码 用临时 PNG 验证中文内容的编码和识别。
func TestE二维码工具类_E识别二维码(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	file := filepath.Join(t.TempDir(), "input.png")
	testcheck.NoError(t, 工具.E生成并保存("测试识别", 256, file, qrcode.E中级))
	in, err := os.Open(file)
	testcheck.NoError(t, err)
	defer in.Close()
	if text, err := 工具.E识别二维码(in); err != nil || text != "测试识别" {
		t.Fatalf("内容 %q，错误 %v", text, err)
	}
}

// TestE二维码类_E创建 检查构造内容和纠错级别。
func TestE二维码类_E创建(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	testcheck.Requiref(t, 码.E内容 == "GoEfun" && 码.E纠错级别 == qrcode.E中级, "二维码属性 %v", 码)
}

// TestE二维码类_E创建2 检查构造内容和纠错级别。
func TestE二维码类_E创建2(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建2("GoEfun", 2, qrcode.E中级)
	testcheck.NoError(t, err)
	testcheck.Requiref(t, 码.E内容 == "GoEfun" && 码.E纠错级别 == qrcode.E中级, "二维码属性 %v", 码)
	if _, err := (qrcode.E二维码类{}).E创建2("ok", 41, qrcode.E中级); err == nil {
		t.Fatal("不支持的版本未报错")
	}
}

// TestE二维码类_E取坐标数组 核对每一行长度并检查前景与背景都存在。
func TestE二维码类_E取坐标数组(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	matrix := 码.E取坐标数组()
	var dark, light bool
	for i, row := range matrix {
		if len(row) != len(matrix) {
			t.Fatalf("第 %d 行长度 %d", i, len(row))
		}
		for _, v := range row {
			dark = dark || v
			light = light || !v
		}
	}
	testcheck.Requiref(t, dark && light, "矩阵中缺少前景或背景")
}

// TestE二维码类_E生成二维码 解码 PNG 后检查边长。
func TestE二维码类_E生成二维码(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	info, err := png.DecodeConfig(bytes.NewReader(码.E生成二维码(192)))
	testcheck.Requiref(t, err == nil && info.Width == 192 && info.Height == 192, "PNG 信息 %v，错误 %v", info, err)
}

// TestE二维码类_E写到接口 确认关闭的目标文件会返回写入错误。
func TestE二维码类_E写到接口(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	f, err := os.CreateTemp(t.TempDir(), "qr")
	testcheck.NoError(t, err)
	testcheck.NoError(t, f.Close())
	if err := 码.E写到接口(256, f); err == nil {
		t.Fatal("已关闭的文件不应写入成功")
	}
}

// TestE二维码类_E取图像文本 核对终端输出包含多行。
func TestE二维码类_E取图像文本(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	if text := 码.E取图像文本(false); strings.Count(text, "\n") < 2 {
		t.Fatalf("终端文本行数不足 %q", text)
	}
}

// TestE二维码类_E取小图像文本 核对终端输出包含多行。
func TestE二维码类_E取小图像文本(t *testing.T) {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	testcheck.NoError(t, err)
	if text := 码.E取小图像文本(false); strings.Count(text, "\n") < 2 {
		t.Fatalf("终端文本行数不足 %q", text)
	}
}

// Test取件码往返属性 使用实际文件验证前导零、多段文字、网址和窄边长图片。
func Test取件码往返属性(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	path := filepath.Join(t.TempDir(), "取件码.png")
	for _, text := range []string{"0386", "青禾书店 · 取件码 0386", "https://example.org/pickup?code=0386&store=1", strings.Repeat("abc123中文", 10)} {
		for _, size := range []int{128, 201, 256, 384} {
			for _, level := range []qrcode.E二维码纠错级别{qrcode.E中级, qrcode.E最高级} {
				testcheck.NoError(t, 工具.E生成并保存(text, size, path, level))
				f, err := os.Open(path)
				testcheck.NoError(t, err)
				got, err := 工具.E识别二维码(f)
				f.Close()
				if err != nil || got != text {
					t.Errorf("边长 %d 纠错 %d 扫回 %q，期望 %q，错误 %v", size, level, got, text, err)
				}
			}
		}
	}
	testcheck.NoError(t, os.WriteFile(path, []byte("非图片"), 0600))
	f, err := os.Open(path)
	testcheck.NoError(t, err)
	defer f.Close()
	if _, err := 工具.E识别二维码(f); err == nil {
		t.Error("无效图片未报错")
	}
}

// Benchmark识别二维码 从文件开头读取已有中文二维码，包含 PNG 解码和文字比对。
func Benchmark识别二维码(b *testing.B) {
	工具 := qrcode.E二维码工具类{}
	path := filepath.Join(b.TempDir(), "取件码.png")
	if err := 工具.E生成并保存("测试识别", 256, path, qrcode.E中级); err != nil {
		b.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		b.Fatal(err)
	}
	defer file.Close()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := file.Seek(0, 0); err != nil {
			b.Fatal(err)
		}
		if got, err := 工具.E识别二维码(file); err != nil || got != "测试识别" {
			b.Fatal(got, err)
		}
	}
}
