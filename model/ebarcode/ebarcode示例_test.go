package ebarcode_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/model/ebarcode"
)

// 使用自动层数编码 Aztec 条码。
func ExampleE生成二维条码() {
	条码, err := ebarcode.E生成二维条码([]byte("Go"), 23, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 2
}

// 使用 A 和 B 包围数字。
func ExampleE生成Codabar() {
	条码, err := ebarcode.E生成Codabar("A1234B")
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 将库存编号编码为 Code 39。
func ExampleE生成Code39() {
	条码, err := ebarcode.E生成Code39("ABC-123", true, false)
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 生成带校验和的 Code 93 条码。
func ExampleE生成Code93() {
	条码, err := ebarcode.E生成Code93("SKU-42", true, false)
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 编码字母和数字混排的编号。
func ExampleE生成Code128() {
	条码, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 生成省略校验和的 Code 128 图像。
func ExampleE生成Code128无校验() {
	条码, err := ebarcode.E生成Code128无校验("A123")
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 把短文本写入 Data Matrix 条码。
func ExampleE生成矩阵条码() {
	条码, err := ebarcode.E生成矩阵条码("GoEfun")
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 2
}

// 由十二位数字生成带校验位的商品条码。
func ExampleE生成EAN() {
	条码, err := ebarcode.E生成EAN("400638133393")
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 使用级别 2 进行纠错编码。
func ExampleE生成PDF417() {
	条码, err := ebarcode.E生成PDF417("GoEfun", 2)
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 2
}

// 把偶数位数字编码成交错二五条码。
func ExampleE生成二五条码() {
	条码, err := ebarcode.E生成二五条码("123456", true)
	if err != nil {
		panic(err)
	}
	fmt.Println(条码.Metadata().Dimensions)
	// Output:
	// 1
}

// 保存条码并读取 PNG 的尺寸。
func ExampleE保存条码到文件() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "label.png")
	if err := ebarcode.E保存条码到文件(code, file); err != nil {
		panic(err)
	}
	f, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	info, err := png.DecodeConfig(f)
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width > 0)
	// Output:
	// true
}

// 保存条码并读取 PNG 的尺寸。
func ExampleE条码_E保存文件() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	条码 := ebarcode.E条码{E条码: code}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "label.png")
	if err := 条码.E保存文件(file); err != nil {
		panic(err)
	}
	f, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	info, err := png.DecodeConfig(f)
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width > 0)
	// Output:
	// true
}

// 将条码放到 300 × 80 的画布上。
func ExampleE条码_E置尺寸() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	条码 := ebarcode.E条码{E条码: code}
	img, err := 条码.E置尺寸(300, 80)
	if err != nil {
		panic(err)
	}
	fmt.Println(img.Bounds().Dx(), img.Bounds().Dy())
	// Output:
	// 300 80
}

// 查看 PNG 的前四个字节。
func ExampleE条码_E到字节数组() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	条码 := ebarcode.E条码{E条码: code}
	data, err := 条码.E到字节数组()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%x\n", data[:4])
	// Output:
	// 89504e47
}

// 查看条码是一维还是二维。
func ExampleE条码_E取元数据() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	条码 := ebarcode.E条码{E条码: code}
	fmt.Println(条码.E取元数据().Dimensions)
	// Output:
	// 1
}

// 读出编号。
func ExampleE条码_E取内容() {
	code, err := ebarcode.E生成Code128("Go2026")
	if err != nil {
		panic(err)
	}
	条码 := ebarcode.E条码{E条码: code}
	fmt.Println(条码.E取内容())
	// Output:
	// Go2026
}
