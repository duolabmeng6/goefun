package barcode_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/duolabmeng6/goefun/v2/barcode"
	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
)

// TestE生成二维条码 验证图像维度和输入约束。
func TestE生成二维条码(t *testing.T) {
	条码, err := barcode.E生成二维条码([]byte("Go"), 23, 0)
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 2 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成二维条码([]byte("Go"), 23, 33)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Codabar 验证图像维度和输入约束。
func TestE生成Codabar(t *testing.T) {
	条码, err := barcode.E生成Codabar("A1234B")
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Codabar("123")) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code39 验证图像维度和输入约束。
func TestE生成Code39(t *testing.T) {
	条码, err := barcode.E生成Code39("ABC-123", true, false)
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code39("你好", false, false)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code93 验证图像维度和输入约束。
func TestE生成Code93(t *testing.T) {
	条码, err := barcode.E生成Code93("SKU-42", true, false)
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code93("你好", false, false)) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code128 验证图像维度和输入约束。
func TestE生成Code128(t *testing.T) {
	条码, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code128("")) != nil, "没有拒绝不合法的输入")
}

// TestE生成Code128无校验 验证图像维度和输入约束。
func TestE生成Code128无校验(t *testing.T) {
	条码, err := barcode.E生成Code128无校验("A123")
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成Code128无校验("")) != nil, "没有拒绝不合法的输入")
}

// TestE生成矩阵条码 验证图像维度和编码内容。
func TestE生成矩阵条码(t *testing.T) {
	条码, err := barcode.E生成矩阵条码("GoEfun")
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 2 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Equal(t, 条码.Content(), "GoEfun")
}

// TestE生成EAN 验证图像维度和输入约束。
func TestE生成EAN(t *testing.T) {
	条码, err := barcode.E生成EAN("400638133393")
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成EAN("123")) != nil, "没有拒绝不合法的输入")
	testcheck.Equal(t, 条码.Content(), "4006381333931")
}

// TestE生成PDF417 验证图像维度和输入约束。
func TestE生成PDF417(t *testing.T) {
	条码, err := barcode.E生成PDF417("GoEfun", 2)
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 2 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成PDF417("abc", 9)) != nil, "没有拒绝不合法的输入")
}

// TestE生成二五条码 验证图像维度和输入约束。
func TestE生成二五条码(t *testing.T) {
	条码, err := barcode.E生成二五条码("123456", true)
	testcheck.NoError(t, err)
	if 条码.Bounds().Empty() || 条码.Metadata().Dimensions != 1 {
		t.Fatalf("图像 %v，元数据 %v", 条码.Bounds(), 条码.Metadata())
	}
	testcheck.Requiref(t, testcheck.ErrOf(barcode.E生成二五条码("123", true)) != nil, "没有拒绝不合法的输入")
	if _, err := barcode.E生成二五条码("123", false); err != nil {
		t.Fatalf("非交错编码失败 %v", err)
	}
}

// TestE保存条码到文件 检查成功写入和目录不存在的错误。
func TestE保存条码到文件(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	file := filepath.Join(t.TempDir(), "code.png")
	testcheck.NoError(t, barcode.E保存条码到文件(code, file))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	testcheck.NoError(t, testcheck.ErrOf(png.Decode(bytes.NewReader(data))))
	file = filepath.Join(t.TempDir(), "missing", "code.png")
	testcheck.Requiref(t, barcode.E保存条码到文件(code, file) != nil, "目录不存在应返回错误")
}

// TestE条码_E保存文件 检查成功写入和目录不存在的错误。
func TestE条码_E保存文件(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	条码 := barcode.E条码{E条码: code}
	file := filepath.Join(t.TempDir(), "code.png")
	testcheck.NoError(t, 条码.E保存文件(file))
	data, err := os.ReadFile(file)
	testcheck.NoError(t, err)
	testcheck.NoError(t, testcheck.ErrOf(png.Decode(bytes.NewReader(data))))
	file = filepath.Join(t.TempDir(), "missing", "code.png")
	testcheck.Requiref(t, 条码.E保存文件(file) != nil, "目录不存在应返回错误")
}

// TestE条码_E置尺寸 检查尺寸过小时对象仍可用。
func TestE条码_E置尺寸(t *testing.T) {
	code, err := barcode.E生成Code128("Go2026")
	testcheck.NoError(t, err)
	条码 := barcode.E条码{E条码: code}
	before := 条码.E条码.Bounds()
	if _, err := 条码.E置尺寸(1, 1); err == nil || 条码.E条码.Bounds() != before {
		t.Fatalf("原尺寸 %v，错误 %v", before, err)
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
