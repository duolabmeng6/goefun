package barcode_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	bar "github.com/boombuler/barcode"
	"github.com/duolabmeng6/goefun/v2/barcode"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// checkCode 检查编码结果有图像，且维度与格式一致。
func checkCode(t *testing.T, code bar.Barcode, err error, dims byte) {
	t.Helper()
	testcheck.NoError(t, err)
	if code.Bounds().Empty() || code.Metadata().Dimensions != dims {
		t.Fatalf("图像 %v，元数据 %v", code.Bounds(), code.Metadata())
	}
}

// TestE生成二维条码 验证图像维度和输入约束。
func TestE生成二维条码(t *testing.T) {
	条码, err := barcode.E生成二维条码([]byte("Go"), 23, 0)
	checkCode(t, 条码, err, 2)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成二维条码([]byte("Go"), 23, 33)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Codabar 验证图像维度和输入约束。
func TestE生成Codabar(t *testing.T) {
	条码, err := barcode.E生成Codabar("A1234B")
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Codabar("123")) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code39 验证图像维度和输入约束。
func TestE生成Code39(t *testing.T) {
	条码, err := barcode.E生成Code39("ABC-123", true, false)
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code39("你好", false, false)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code93 验证图像维度和输入约束。
func TestE生成Code93(t *testing.T) {
	条码, err := barcode.E生成Code93("SKU-42", true, false)
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code93("你好", false, false)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code128 验证图像维度和输入约束。
func TestE生成Code128(t *testing.T) {
	条码, err := barcode.E生成Code128("Go2026")
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code128("")) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code128无校验 验证图像维度和输入约束。
func TestE生成Code128无校验(t *testing.T) {
	条码, err := barcode.E生成Code128无校验("A123")
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code128无校验("")) != nil, "没有拒绝不合法的输入")
}

// TestE生成矩阵条码 验证图像维度和编码内容。
func TestE生成矩阵条码(t *testing.T) {
	条码, err := barcode.E生成矩阵条码("GoEfun")
	checkCode(t, 条码, err, 2)
	testcheck.Equal(t, 条码.Content(), "GoEfun")
}

// TestE生成EAN 验证图像维度和输入约束。
func TestE生成EAN(t *testing.T) {
	条码, err := barcode.E生成EAN("400638133393")
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成EAN("123")) != nil, "没有拒绝不合法的输入")
	testcheck.Equal(t, 条码.Content(), "4006381333931")
}

// TestE生成PDF417 验证图像维度和输入约束。
func TestE生成PDF417(t *testing.T) {
	条码, err := barcode.E生成PDF417("GoEfun", 2)
	checkCode(t, 条码, err, 2)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成PDF417("abc", 9)) != nil, "没有拒绝不合法的输入")
}

// TestE生成二五条码 验证图像维度和输入约束。
func TestE生成二五条码(t *testing.T) {
	条码, err := barcode.E生成二五条码("123456", true)
	checkCode(t, 条码, err, 1)
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成二五条码("123", true)) != nil, "没有拒绝不合法的输入")
	if _, err := barcode.E生成二五条码("123", false); err != nil {
		t.Fatalf("非交错编码失败 %v", err)
	}
}

// checkSave 检查可重开的 PNG，编码出错不得截断旧图，目录不存在要报告错误。
func checkSave(t *testing.T, save func(bar.Barcode, string) error) {
	t.Helper()
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	path := filepath.Join(t.TempDir(), "code.png")
	testcheck.NoError(t, save(code, path))
	data, err := os.ReadFile(path)
	testcheck.NoError(t, err)
	testcheck.NoError(t, testcheck.ErrOf(png.Decode(bytes.NewReader(data))))
	broken := &label{Gray16: image.NewGray16(image.Rect(0, 0, 0, 1))}
	for _, bad := range []bar.Barcode{nil, broken} {
		testcheck.Requiref(t, save(bad, path) != nil, "无效图像 %T 没有报错", bad)
		after, err := os.ReadFile(path)
		testcheck.NoError(t, err)
		testcheck.Requiref(t, bytes.Equal(data, after), "编码失败覆盖了原图")
	}
	testcheck.Requiref(t, save(code, filepath.Join(t.TempDir(), "missing", "code.png")) != nil, "目录不存在应返回错误")
}

// TestE保存条码到文件 验证直接保存。
func TestE保存条码到文件(t *testing.T) {
	checkSave(t, barcode.E保存条码到文件)
}

// TestE条码_E保存文件 验证通过对象保存。
func TestE条码_E保存文件(t *testing.T) {
	checkSave(t, func(code bar.Barcode, path string) error {
		return (&barcode.E条码{E条码: code}).E保存文件(path)
	})
}

// TestE条码_E置尺寸 尺寸无效时原图和校验和仍可用。
func TestE条码_E置尺寸(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	item := barcode.E条码{E条码: code}
	for _, size := range [][2]int{{1, 1}, {400, 0}, {400, -1}, {400, -64}, {0, 48}, {-1, 48}} {
		before := item.E条码
		if result, err := item.E置尺寸(size[0], size[1]); err == nil || result != nil || item.E条码 != before {
			t.Fatalf("无效尺寸 %v 未保留原图，错误 %v", size, err)
		}
		scaled, err := item.E置尺寸(400, 48)
		testcheck.NoError(t, err)
		testcheck.Equal(t, scaled.(bar.BarcodeIntCS).CheckSum(), code.(bar.BarcodeIntCS).CheckSum())
	}
}

// TestE条码_E到字节数组 用 PNG 解码器核对输出大小。
func TestE条码_E到字节数组(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	条码 := barcode.E条码{E条码: code}
	data, err := 条码.E到字节数组()
	testcheck.NoError(t, err)
	img, err := png.Decode(bytes.NewReader(data))
	testcheck.Requiref(t, err == nil && img.Bounds() == code.Bounds(), "图像尺寸不符，错误 %v", err)
}

// TestE条码_E取元数据 比较包装前后的元数据。
func TestE条码_E取元数据(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	条码 := barcode.E条码{E条码: code}
	if got := 条码.E取元数据(); got != code.Metadata() {
		t.Errorf("得到 %v，期望 %v", got, code.Metadata())
	}
}

// TestE条码_E取内容 确认缩放不改变内容。
func TestE条码_E取内容(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	条码 := barcode.E条码{E条码: code}
	testcheck.NoError(t, testcheck.ErrOf(条码.E置尺寸(300, 80)))
	testcheck.Equal(t, 条码.E取内容(), "Go2026")
}

// label 在同一个灰度图上切换打印机的维度设置。
type label struct {
	*image.Gray16
	dims  byte
	pixel color.Gray16
}

// At 模拟每次读像素都复用同一块颜色内存的图像。
func (l *label) At(x, y int) color.Color {
	l.pixel = l.Gray16At(x, y)
	return &l.pixel
}

// Metadata 返回当前打印设置。
func (l *label) Metadata() bar.Metadata { return bar.Metadata{Dimensions: l.dims} }

// Content 返回这张测试标签的编号。
func (l *label) Content() string { return "0386" }

// Test重印标签 同一条码可以先作为二维图缩放，再用首行印制一维图。两份输出都必须保持独立。
func Test重印标签(t *testing.T) {
	src := &label{Gray16: image.NewGray16(image.Rect(0, 0, 6, 4)), dims: 2}
	src.SetGray16(3, 3, color.Gray16{Y: 0xffff})
	src.SetGray16(1, 0, color.Gray16{Y: 0x7412})
	a := barcode.E条码{E条码: src}
	_, err := a.E置尺寸(91, 69)
	testcheck.NoError(t, err)
	src.dims = 1
	b := barcode.E条码{E条码: src}
	_, err = b.E置尺寸(91, 69)
	testcheck.NoError(t, err)
	var last []byte
	for _, item := range []*barcode.E条码{&b, &a, &b, &a} {
		got, err := item.E到字节数组()
		testcheck.NoError(t, err)
		var want bytes.Buffer
		testcheck.NoError(t, png.Encode(&want, item.E条码))
		clear(last)
		testcheck.Requiref(t, bytes.Equal(got, want.Bytes()), "复用后标签内容变化")
		last = got
	}
}
