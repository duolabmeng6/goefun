package qrcode_test

import (
	"bytes"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/qrcode"
	qrgen "github.com/skip2/go-qrcode"
)

// TestE二维码工具类_E生成二维码 检查超出二维码容量时的错误。
func TestE二维码工具类_E生成二维码(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	testcheck.Requiref(t, testcheck.ErrOf(工具.E生成二维码(strings.Repeat("x", 10000), 256, qrcode.E中级)) != nil, "没有拒绝超长内容")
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
	testcheck.Requiref(t, 工具.E生成并保存("GoEfun", 256, file, qrcode.E中级) != nil, "无效路径未报错")
}

// TestE二维码工具类_E生成并保存2 核对纸色、墨色、边长和保存错误。制码失败时不得覆盖已有图片。
func TestE二维码工具类_E生成并保存2(t *testing.T) {
	write := (qrcode.E二维码工具类{}).E生成并保存2
	file := filepath.Join(t.TempDir(), "qr.png")
	paper, ink := color.RGBA{255, 248, 227, 255}, color.RGBA{11, 34, 66, 255}
	testcheck.NoError(t, write("GoEfun", 256, file, paper, ink, qrcode.E中级))
	data := testcheck.Result(os.ReadFile(file)).Must(t)
	img := testcheck.Result(png.Decode(bytes.NewReader(data))).Must(t)
	testcheck.Requiref(t, img.Bounds().Dx() == 256 && img.Bounds().Dy() == 256, "边长 %v", img.Bounds())
	// 小型码四周留白，左上定位符的外框从第 4 格开始。
	for at, want := range map[int]color.RGBA{0: paper, 40: ink, 255: paper} {
		testcheck.Equalf(t, color.RGBAModel.Convert(img.At(at, at)), color.Color(want), "像素 (%d,%d) 颜色错误", at, at)
	}
	for _, text := range []string{"", strings.Repeat("x", 10000)} {
		testcheck.Requiref(t, write(text, 256, file, paper, ink, qrcode.E中级) != nil, "应拒绝长度 %d", len(text))
	}
	testcheck.Requiref(t, write("GoEfun", 256, file, nil, ink, qrcode.E中级) != nil, "背景色缺失未报错")
	testcheck.Requiref(t, write("GoEfun", 256, file, paper, nil, qrcode.E中级) != nil, "前景色缺失未报错")
	testcheck.DeepEqual(t, testcheck.Result(os.ReadFile(file)).Must(t), data)
	testcheck.Requiref(t, write("GoEfun", 256, filepath.Join(t.TempDir(), "missing", "qr.png"), paper, ink, qrcode.E中级) != nil, "无效路径未报错")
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
	testcheck.Requiref(t, 码.E写出文件(256, file) != nil, "无效路径未报错")
}

// TestE二维码工具类_E识别二维码 用临时 PNG 验证中文内容的编码和识别。
func TestE二维码工具类_E识别二维码(t *testing.T) {
	工具 := qrcode.E二维码工具类{}
	file := filepath.Join(t.TempDir(), "input.png")
	testcheck.NoError(t, 工具.E生成并保存("测试识别", 256, file, qrcode.E中级))
	in := testcheck.Result(os.Open(file)).Must(t)
	defer in.Close()
	testcheck.Result(工具.E识别二维码(in)).Require(t, "测试识别", "内容")
}

// TestE二维码类_E创建 检查构造内容和纠错级别。
func TestE二维码类_E创建(t *testing.T) {
	码 := testcheck.Result(qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)).Must(t)
	testcheck.Requiref(t, 码.E内容 == "GoEfun" && 码.E纠错级别 == qrcode.E中级, "二维码属性 %v", 码)
}

// TestE二维码类_E创建2 检查构造内容和纠错级别。
func TestE二维码类_E创建2(t *testing.T) {
	码 := testcheck.Result(qrcode.E二维码类{}.E创建2("GoEfun", 2, qrcode.E中级)).Must(t)
	testcheck.Requiref(t, 码.E内容 == "GoEfun" && 码.E纠错级别 == qrcode.E中级, "二维码属性 %v", 码)
	testcheck.Requiref(t, testcheck.ErrOf((qrcode.E二维码类{}).E创建2("ok", 41, qrcode.E中级)) != nil, "不支持的版本未报错")
}

// Test重印与预览属性 在同一张票上切换留白、配色和尺寸。用独立对象验证 PNG 字节和两种终端预览。
func Test重印与预览属性(t *testing.T) {
	const text = "GoEfun"
	q := testcheck.Result(qrcode.E二维码类{}.E创建(text, qrcode.E中级)).Must(t)
	for _, trim := range []bool{false, true, false} {
		ref := testcheck.Result(qrgen.New(text, qrgen.Medium)).Must(t)
		q.E禁用边框, ref.DisableBorder = trim, trim
		q.E背景颜色, q.E前景颜色 = nil, nil
		if trim {
			q.E前景颜色 = color.NRGBA{11, 34, 66, 214}
			q.E背景颜色 = color.NRGBA{255, 248, 227, 255}
			ref.BackgroundColor, ref.ForegroundColor = q.E背景颜色, q.E前景颜色
		}
		matrix := q.E取坐标数组()
		testcheck.DeepEqual(t, matrix, ref.Bitmap())
		testcheck.Requiref(t, len(matrix) > 0, "空矩阵")
		var dark, light bool
		for i, row := range matrix {
			testcheck.Requiref(t, len(row) == len(matrix), "第 %d 行长度 %d", i, len(row))
			dark = dark || slices.Contains(row, true)
			light = light || slices.Contains(row, false)
			clear(row)
		}
		testcheck.Requiref(t, dark && light, "矩阵中缺少前景或背景")
		for _, reverse := range []bool{true, false} {
			testcheck.Equal(t, q.E取图像文本(reverse), ref.ToString(reverse))
			testcheck.Equal(t, q.E取小图像文本(reverse), ref.ToSmallString(reverse))
		}
		for _, size := range []int{-3, 0, 1, 192, 201, 256} {
			got := q.E生成二维码(size)
			want := testcheck.Result(ref.PNG(size)).Must(t)
			testcheck.Requiref(t, bytes.Equal(got, want), "留白切换 %v，边长参数 %d", trim, size)
			if size == 192 {
				info := testcheck.Result(png.DecodeConfig(bytes.NewReader(got))).Must(t)
				testcheck.Requiref(t, info.Width == size && info.Height == size, "图片尺寸 %v", info)
			}
			clear(got)
		}
	}
	testcheck.Requiref(t, q.E生成二维码(math.MinInt) == nil, "超出 PNG 范围的尺寸")
}

// Test未制码拒绝写入 检查没有图案的对象不会创建空文件。
func Test未制码拒绝写入(t *testing.T) {
	path := filepath.Join(t.TempDir(), "留空.png")
	var empty qrcode.E二维码类
	testcheck.Requiref(t, empty.E写出文件(128, path) != nil && empty.E生成二维码(128) == nil, "未创建就能打印")
	testcheck.RequireErrorIs(t, testcheck.ErrOf(os.Stat(path)), os.ErrNotExist)
}

// TestE二维码类_E写到接口 确认关闭的目标文件会返回写入错误。
func TestE二维码类_E写到接口(t *testing.T) {
	码 := testcheck.Result(qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)).Must(t)
	f := testcheck.Result(os.CreateTemp(t.TempDir(), "qr")).Must(t)
	testcheck.NoError(t, f.Close())
	testcheck.Requiref(t, 码.E写到接口(256, f) != nil, "已关闭的文件不应写入成功")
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
				testcheck.Checkf(t, err == nil && got == text, "边长 %d 纠错 %d 扫回 %q，期望 %q，错误 %v", size, level, got, text, err)
			}
		}
	}
	testcheck.NoError(t, os.WriteFile(path, []byte("非图片"), 0600))
	f := testcheck.Result(os.Open(path)).Must(t)
	defer f.Close()
	testcheck.Checkf(t, testcheck.ErrOf(工具.E识别二维码(f)) != nil, "无效图片未报错")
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
