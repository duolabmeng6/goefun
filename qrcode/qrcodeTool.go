// Package qrcode 生成、保存和识别二维码，也可以在终端中显示二维码。
package qrcode

import (
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"
	qrgen "github.com/skip2/go-qrcode"
)

// E二维码纠错级别 是二维码的纠错级别类型，使用来自 qrgen 库的原生纠错级别。
type E二维码纠错级别 = qrgen.RecoveryLevel

const (
	// E低级 表示7%的错误恢复率
	E低级 E二维码纠错级别 = qrgen.Low
	// E中级 表示15%的错误恢复率
	E中级 E二维码纠错级别 = qrgen.Medium
	// E高级 表示25%的错误恢复率
	E高级 E二维码纠错级别 = qrgen.High
	// E最高级 表示30%的错误恢复率
	E最高级 E二维码纠错级别 = qrgen.Highest
)

// E二维码工具类 提供二维码生成和识别的工具方法
type E二维码工具类 struct{}

// E生成二维码 将文本编码为指定纠错级别的 PNG 字节，返回图像或错误。
//
// 正尺寸指定目标边长，过小时会按最小可用尺寸绘制。负值表示每个模块使用的像素数的相反数。
func (E二维码工具类) E生成二维码(二维码内容 string, 尺寸 int, 纠错级别 E二维码纠错级别) ([]byte, error) {
	return qrgen.Encode(二维码内容, qrgen.RecoveryLevel(纠错级别), 尺寸)
}

// E生成并保存 生成黑白二维码并写入指定 PNG 文件。尺寸以像素为单位，编码或写文件失败时返回错误。
func (E二维码工具类) E生成并保存(二维码内容 string, 尺寸 int, 保存文件名 string, 纠错级别 E二维码纠错级别) error {
	return qrgen.WriteFile(二维码内容, qrgen.RecoveryLevel(纠错级别), 尺寸, 保存文件名)
}

// E生成并保存2 用指定的背景色和前景色生成二维码并写入 PNG 文件，失败时返回错误。
//
// 颜色参数先背景后前景，均不能为 nil。请选择有足够对比度的配色。
func (E二维码工具类) E生成并保存2(二维码内容 string, 尺寸 int, 保存文件名 string, 背景颜色, 前景颜色 color.Color, 纠错级别 E二维码纠错级别) error {
	if 背景颜色 == nil || 前景颜色 == nil {
		return errors.New("二维码背景色和前景色不能为空")
	}
	code, err := qrgen.New(二维码内容, 纠错级别)
	if err != nil {
		return err
	}
	code.BackgroundColor, code.ForegroundColor = 背景颜色, 前景颜色
	return code.WriteFile(尺寸, 保存文件名)
}

// E识别二维码 从文件当前位置读取 PNG、JPEG 等图片，返回二维码原文或解码错误。
// 保留数字前导零和多段内容。文件由调用者关闭。
func (E二维码工具类) E识别二维码(file *os.File) (string, error) {
	img, _, err := image.Decode(file)
	if err != nil {
		return "", err
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	result, err := qrcode.NewQRCodeReader().DecodeWithoutHints(bitmap)
	if err == nil {
		return result.GetText(), nil
	}
	// 模块边长不是整数时，定位器可能算错版本。对正放的方形码再按模块中心采样。
	if matrix, e := bitmap.GetBlackMatrix(); e == nil {
		if text, ok := readAligned(matrix); ok {
			return text, nil
		}
	}
	return "", err
}

// readAligned 用左上定位符的七格黑边估算格数，取最接近的合法边长 21、25、…、177。
// 只负责采样。格式、纠错和分段解码仍由同一个库校验。
func readAligned(m *gozxing.BitMatrix) (string, bool) {
	r := m.GetEnclosingRectangle()
	if r == nil || r[2] != r[3] || r[2] < 21 {
		return "", false
	}
	left, top, w := r[0], r[1], r[2]
	run := 0
	for run < w && m.Get(left+run, top) {
		run++
	}
	if run == 0 {
		return "", false
	}
	estimate := (7*w + run/2) / run
	side := (estimate+1)/4*4 + 1
	if side < 21 || side > 177 || side > w {
		return "", false
	}
	grid, _ := gozxing.NewSquareBitMatrix(side)
	for y := range side {
		for x := range side {
			if m.Get(left+(2*x+1)*w/(2*side), top+(2*y+1)*w/(2*side)) {
				grid.Set(x, y)
			}
		}
	}
	result, err := decoder.NewDecoder().Decode(grid, nil)
	if err != nil {
		return "", false
	}
	return result.GetText(), true
}

// E二维码类 表示二维码对象，包括其内容和属性
type E二维码类 struct {
	E内容    string        // 二维码的内容
	E纠错级别  E二维码纠错级别      // 二维码的纠错级别
	E前景颜色  color.Color   // 二维码的前景颜色
	E背景颜色  color.Color   // 二维码的背景颜色
	E禁用边框  bool          // 是否禁用二维码的边框
	qrCode *qrgen.QRCode // 内部的二维码对象
}

// E创建 根据文本和纠错级别创建新对象，自动选择二维码版本。内容过长或参数不合法时可能返回错误。
func (E二维码类) E创建(二维码内容 string, 级别 E二维码纠错级别) (*E二维码类, error) {
	qrCode, err := qrgen.New(二维码内容, qrgen.RecoveryLevel(级别))
	if err != nil {
		return nil, err
	}
	return &E二维码类{E内容: 二维码内容, E纠错级别: 级别, qrCode: qrCode}, nil
}

// E创建2 按指定的二维码版本和纠错级别创建新对象。版本取 1 到 40，超出范围或内容过长时返回错误。
func (E二维码类) E创建2(二维码内容 string, 版本号 int, 级别 E二维码纠错级别) (*E二维码类, error) {
	qrCode, err := qrgen.NewWithForcedVersion(二维码内容, 版本号, qrgen.RecoveryLevel(级别))
	if err != nil {
		return nil, err
	}
	return &E二维码类{E内容: 二维码内容, E纠错级别: 级别, qrCode: qrCode}, nil
}

// E取坐标数组 返回按行排列的二维码方阵，true 表示前景模块。矩阵包含边框。
func (qr *E二维码类) E取坐标数组() [][]bool {
	return qr.qrCode.Bitmap()
}

// E生成二维码 将已创建的二维码绘制为指定尺寸的 PNG 字节。写入失败返回 nil。
func (qr *E二维码类) E生成二维码(尺寸 int) []byte {
	data, _ := qr.qrCode.PNG(尺寸)
	return data
}

// E写到接口 将指定尺寸的二维码以 PNG 格式写入已打开的文件，返回写入错误。文件由调用者关闭。
func (qr *E二维码类) E写到接口(尺寸 int, w *os.File) error {
	return qr.qrCode.Write(尺寸, w)
}

// E写出文件 将二维码以指定尺寸写到 PNG 文件，目标已存在时覆盖。写入失败返回错误。
func (qr *E二维码类) E写出文件(尺寸 int, 文件名 string) error {
	return qr.qrCode.WriteFile(尺寸, 文件名)
}

// E取图像文本 将二维码转换为适合终端显示的多行文本，传 true 交换明暗模块。
func (qr *E二维码类) E取图像文本(反向颜色 bool) string {
	return qr.qrCode.ToString(反向颜色)
}

// E取小图像文本 用紧凑字符表示二维码，传 true 时反转明暗。可用于终端预览。
func (qr *E二维码类) E取小图像文本(反向颜色 bool) string {
	return qr.qrCode.ToSmallString(反向颜色)
}
