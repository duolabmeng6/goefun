// Package ebarcode 生成一维和二维条码，并支持缩放和导出 PNG。
package ebarcode

import (
	"bytes"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/aztec"
	"github.com/boombuler/barcode/codabar"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/code39"
	"github.com/boombuler/barcode/code93"
	"github.com/boombuler/barcode/datamatrix"
	"github.com/boombuler/barcode/ean"
	"github.com/boombuler/barcode/pdf417"
	"github.com/boombuler/barcode/twooffive"
	"image/png"
	"os"
)

// E生成二维条码 将字节编码为 Aztec 二维条码，返回图像或错误。
//
// 最小错误参数为纠错百分比。层数传 0 自动选择，也可指定可容纳内容的层数。
func E生成二维条码(欲生成的数据 []byte, 最小错误 int, 层数 int) (barcode.Barcode, error) {
	return aztec.Encode(欲生成的数据, 最小错误, 层数)
}

// E生成Codabar 编码 Codabar 条码，内容须用 A、B、C、D 中的字符作为起止符。格式无效时返回错误。
func E生成Codabar(条码内容 string) (barcode.Barcode, error) {
	return codabar.Encode(条码内容)
}

// E生成Code39 生成 Code 39 条码。两个开关分别控制是否附加校验和及启用扩展 ASCII 编码，字符不受支持时返回错误。
func E生成Code39(条码内容 string, 包含校验和 bool, ASCII模式 bool) (barcode.Barcode, error) {
	return code39.Encode(条码内容, 包含校验和, ASCII模式)
}

// E生成Code93 生成 Code 93 条码。两个开关分别控制是否附加校验和及启用扩展 ASCII 编码，字符不受支持时返回错误。
func E生成Code93(条码内容 string, 包含校验和 bool, ASCII模式 bool) (barcode.Barcode, error) {
	return code93.Encode(条码内容, 包含校验和, ASCII模式)
}

// E生成Code128 生成含校验信息的 Code 128 条码。内容为空、超过 80 个码点或无法编码时返回错误。
func E生成Code128(条码内容 string) (barcode.Barcode, error) {
	return code128.Encode(条码内容)
}

// E生成Code128无校验 生成省略校验和的 Code 128 条码，内容无效时返回错误。需要标准校验时使用 [E生成Code128]。
func E生成Code128无校验(条码内容 string) (barcode.Barcode, error) {
	return code128.EncodeWithoutChecksum(条码内容)
}

// E生成矩阵条码 将文本编码为 Data Matrix 二维条码，内容超出容量时返回错误。
func E生成矩阵条码(条码内容 string) (barcode.Barcode, error) {
	return datamatrix.Encode(条码内容)
}

// E生成EAN 生成 EAN 商品条码。输入 7 或 12 位数字时补校验位，输入 8 或 13 位时检查校验位。格式错误时返回错误。
func E生成EAN(条码内容 string) (barcode.Barcode, error) {
	return ean.Encode(条码内容)
}

// E生成PDF417 按指定纠错级别生成 PDF417 条码。有效级别为 0 到 8，级别或输入无效时返回错误。
func E生成PDF417(条码内容 string, 纠错级别 byte) (barcode.Barcode, error) {
	return pdf417.Encode(条码内容, 纠错级别)
}

// E生成二五条码 将非空数字串编码为二五条码，启用交错编码时长度必须为偶数。输入不合法时返回错误。
func E生成二五条码(条码内容 string, 启用交错编码 bool) (barcode.Barcode, error) {
	return twooffive.Encode(条码内容, 启用交错编码)
}

// E保存条码到文件 将有效的条码图像编码为 PNG，创建或截断指定文件。父目录必须存在，创建或编码失败时返回错误。
func E保存条码到文件(条码对象 barcode.Barcode, 文件名 string) error {
	// 打开文件
	file, err := os.Create(文件名)
	if err != nil {
		return err
	}
	defer file.Close()

	// 将条码对象以PNG格式写入文件
	err = png.Encode(file, 条码对象)
	if err != nil {
		return err
	}

	return nil
}

// E条码接口 约定条码的缩放、保存和查询行为。
type E条码接口 interface {

	// E置尺寸 调整图像宽高。
	E置尺寸(宽度, 高度 int) (barcode.Barcode, error)

	// E保存文件 写入指定的 PNG 文件。
	E保存文件(文件名 string) error

	// E到字节数组 返回 PNG 编码结果。
	E到字节数组() ([]byte, error)

	// E取元数据 返回条码类型和维度。
	E取元数据() barcode.Metadata

	// E取内容 返回条码记录的内容。
	E取内容() string
}

// E条码 封装已有的条码图像。调用方法前需为 E条码 字段赋值。
type E条码 struct {
	E条码 barcode.Barcode
}

// E置尺寸 按像素缩放条码并更新对象，返回缩放后的图像。尺寸太小或类型不受支持时返回错误，原图保留。
func (e *E条码) E置尺寸(宽度, 高度 int) (barcode.Barcode, error) {
	// 调用barcode库的Scale方法调整尺寸
	scaled, err := barcode.Scale(e.E条码, 宽度, 高度)
	if err != nil {
		return nil, err
	}
	e.E条码 = scaled
	return e.E条码, nil
}

// E保存文件 将当前条码保存为 PNG，覆盖同名文件。返回文件创建或编码错误。
func (e *E条码) E保存文件(文件名 string) error {
	return E保存条码到文件(e.E条码, 文件名)
}

// E到字节数组 在内存中将当前条码编码为 PNG，返回图像字节或编码错误。
func (e *E条码) E到字节数组() ([]byte, error) {
	// 使用内存缓冲区保存条码图像
	var buf []byte
	buffer := bytes.NewBuffer(buf)
	err := png.Encode(buffer, e.E条码)
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// E取元数据 返回底层条码的编码类型与维度。
func (e *E条码) E取元数据() barcode.Metadata {
	return e.E条码.Metadata()
}

// E取内容 读取底层对象记录的条码内容，无需解析图像。
func (e *E条码) E取内容() string {
	return e.E条码.Content()
}
