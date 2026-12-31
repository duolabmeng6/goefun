// Package barcode 生成一维和二维条码，并支持缩放和导出 PNG。
package barcode

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"sync"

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

// E保存条码到文件 将条码编码为 PNG，成功后才创建或截断文件。父目录必须存在。
func E保存条码到文件(条码对象 barcode.Barcode, 文件名 string) error {
	return (&E条码{E条码: 条码对象}).E保存文件(文件名)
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

// E置尺寸 按像素缩放条码，成功时更新对象并返回新图。宽高必须为正，且足以容纳原条码。
// 尺寸太小或类型不受支持时返回错误，原图保留。一维条码有校验和时，缩放后仍可用 [barcode.BarcodeIntCS] 读取。
func (e *E条码) E置尺寸(宽度, 高度 int) (barcode.Barcode, error) {
	if e.E条码 == nil || 宽度 <= 0 || 高度 <= 0 {
		return nil, errors.New("条码不能为空，宽度和高度必须大于零")
	}
	scaled, err := barcode.Scale(e.E条码, 宽度, 高度)
	if err != nil {
		return nil, err
	}
	// 一维图每行相同。二维图按整数倍居中放大，余数留作四周的空白。
	step, top := 高度, 0
	if scaled.Metadata().Dimensions == 2 {
		rect := e.E条码.Bounds()
		step = 1
		if !rect.Empty() {
			step = min(宽度/rect.Dx(), 高度/rect.Dy())
			top = (高度 - step*rect.Dy()) / 2
		}
	}
	if step > 1 && 宽度 <= maxRowWidth {
		s := scaledRows{scaled, step, top}
		scaled = s
		if cs, ok := s.Barcode.(barcode.BarcodeIntCS); ok {
			scaled = checkedRows{s, cs}
		}
	}
	e.E条码 = scaled
	return e.E条码, nil
}

// E保存文件 将当前条码保存为 PNG，编码成功后覆盖同名文件。编码或写入失败时返回错误。
// 写盘使用 [os.WriteFile]，写入途中出错可能只留下部分数据。
func (e *E条码) E保存文件(文件名 string) error {
	data, err := e.E到字节数组()
	if err != nil {
		return err
	}
	return os.WriteFile(文件名, data, 0o666)
}

// E到字节数组 将当前条码编码为 PNG。成功时返回独立的图像字节，失败时返回 nil 和错误。
func (e *E条码) E到字节数组() ([]byte, error) {
	if e.E条码 == nil {
		return nil, errors.New("条码为空")
	}
	j := pngJobs.Get().(*pngJob)
	var enc png.Encoder
	var src image.Image = e.E条码
	// 每个工作区最多保留 8,192 个灰度值和对应的 PNG 行缓冲。
	b := src.Bounds()
	if !b.Empty() && b.Dx() <= maxRowWidth && src.ColorModel() == color.Gray16Model {
		j.Image = e.E条码
		if info, ok := src.(interface{ runs() (int, int) }); ok {
			j.step, j.top = info.runs()
			j.y = -2 // 首次读取第 0 行时也要刷新，包括上方留白。
			if cap(j.row) < b.Dx() {
				j.row = make([]color.Color, b.Dx())
			}
			j.row = j.row[:b.Dx()]
		}
		src, enc.BufferPool = j, j
	}
	if err := enc.Encode(&j.Buffer, src); err != nil {
		return nil, err
	}
	data := j.Bytes()
	// 编码工作区会记住本次图像和写入目标，归还前解除所有引用。
	clear(j.row)
	*j = pngJob{buf: j.buf, row: j.row[:0]}
	pngJobs.Put(j)
	return data, nil
}

// At 在放大图重复的行间复用一次灰度转换的结果。访问次序改变时重新取一行。
func (j *pngJob) At(x, y int) color.Color {
	if len(j.row) == 0 {
		return j.Image.At(x, y)
	}
	if j.y != y {
		// 只有紧邻上一行且处于同一组时，才能直接复用。见 P173。
		if y != j.y+1 || y >= j.top && (y-j.top)%j.step == 0 {
			for i := range j.row {
				// 自定义图像可能反复返回同一颜色指针，按 PNG 的规则保留当前灰度。
				j.row[i] = color.Gray16Model.Convert(j.Image.At(i, y))
			}
		}
		j.y = y
	}
	return j.row[x]
}

// maxRowWidth 限制每个工作区里的像素行宽度。
const maxRowWidth = 8192

// pngJob 只复用编码器内部的工作区，不保留调用方的图像、文件和结果字节。
type pngJob struct {
	image.Image
	bytes.Buffer
	buf          *png.EncoderBuffer
	row          []color.Color
	y, step, top int
}

// Get 提供本次独占的编码工作区。
func (j *pngJob) Get() *png.EncoderBuffer { return j.buf }

// Put 接收标准库归还的编码工作区。
func (j *pngJob) Put(buf *png.EncoderBuffer) { j.buf = buf }

// scaledRows 记录缩放时的行高和上方留白。此后更改原图的维度信息不会改变已有的图像。
type scaledRows struct {
	barcode.Barcode `json:"-"`
	step, top       int
}

// runs 返回每组重复的行数和上方的留白。
func (m scaledRows) runs() (int, int) { return m.step, m.top }

// checkedRows 为带校验和的条码保留 CheckSum 方法。
type checkedRows struct {
	scaledRows
	checkSum
}

// checkSum 单独转发校验和，其他方法从 scaledRows 取得。
type checkSum interface {
	// CheckSum 返回原始校验和。
	CheckSum() int
}

// pngJobs 中的工作区由每次编码独占。
var pngJobs = sync.Pool{New: func() any { return new(pngJob) }}

// E取元数据 返回底层条码的编码类型与维度。
func (e *E条码) E取元数据() barcode.Metadata {
	return e.E条码.Metadata()
}

// E取内容 读取底层对象记录的条码内容，无需解析图像。
func (e *E条码) E取内容() string {
	return e.E条码.Content()
}
