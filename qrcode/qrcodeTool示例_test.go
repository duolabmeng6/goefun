package qrcode_test

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/qrcode"
)

// 在内存中生成 PNG 并查看图像边长。
func ExampleE二维码工具类_E生成二维码() {
	工具 := qrcode.E二维码工具类{}
	data, err := 工具.E生成二维码("GoEfun", 256, qrcode.E中级)
	if err != nil {
		panic(err)
	}
	info, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 输出二维码并检查文件中的 PNG 尺寸。
func ExampleE二维码工具类_E生成并保存() {
	工具 := qrcode.E二维码工具类{}
	dir, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	检查示例错误(工具.E生成并保存("GoEfun", 256, file, qrcode.E中级))
	in, err := os.Open(file)
	检查示例错误(err)
	defer in.Close()
	info, err := png.DecodeConfig(in)
	检查示例错误(err)
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 在米白底纸上印深蓝取件码，读回左上角核对纸色。
func ExampleE二维码工具类_E生成并保存2() {
	dir, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "取件码.png")
	paper := color.RGBA{255, 248, 227, 255}
	ink := color.RGBA{11, 34, 66, 255}
	检查示例错误(qrcode.E二维码工具类{}.E生成并保存2("000386", 256, path, paper, ink, qrcode.E中级))
	data, err := os.ReadFile(path)
	检查示例错误(err)
	img, err := png.Decode(bytes.NewReader(data))
	检查示例错误(err)
	fmt.Println(img.Bounds().Dx(), img.Bounds().Dy(), color.RGBAModel.Convert(img.At(0, 0)) == paper)
	// Output:
	// 256 256 true
}

// 输出二维码并检查文件中的 PNG 尺寸。
func ExampleE二维码类_E写出文件() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	检查示例错误(err)
	dir, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	检查示例错误(码.E写出文件(256, file))
	in, err := os.Open(file)
	检查示例错误(err)
	defer in.Close()
	info, err := png.DecodeConfig(in)
	检查示例错误(err)
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 写入二维码，再打开文件识别原文。
func ExampleE二维码工具类_E识别二维码() {
	工具 := qrcode.E二维码工具类{}
	dir, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	检查示例错误(工具.E生成并保存("GoEfun", 256, file, qrcode.E中级))
	in, err := os.Open(file)
	检查示例错误(err)
	defer in.Close()
	内容, err := 工具.E识别二维码(in)
	检查示例错误(err)
	fmt.Println(内容)
	// Output:
	// GoEfun
}

// 自动选择二维码版本。
func ExampleE二维码类_E创建() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E内容, 码.E纠错级别 == qrcode.E中级)
	// Output:
	// GoEfun true
}

// 指定二维码版本 2。
func ExampleE二维码类_E创建2() {
	码, err := qrcode.E二维码类{}.E创建2("GoEfun", 2, qrcode.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E内容, 码.E纠错级别 == qrcode.E中级)
	// Output:
	// GoEfun true
}

// 同一取件码分别用于普通纸和自带留白的标签纸。
func ExampleE二维码类_E取坐标数组() {
	码, err := qrcode.E二维码类{}.E创建("000386", qrcode.E中级)
	if err != nil {
		panic(err)
	}
	普通纸 := 码.E取坐标数组()
	码.E禁用边框 = true
	标签纸 := 码.E取坐标数组()
	fmt.Println(len(普通纸), len(标签纸), len(标签纸) == len(标签纸[0]))
	// Output:
	// 29 21 true
}

// 检查输出的 PNG 格式头。
func ExampleE二维码类_E生成二维码() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%x\n", 码.E生成二维码(256)[:4])
	// Output:
	// 89504e47
}

// 将图像写入打开的文件。
func ExampleE二维码类_E写到接口() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	检查示例错误(err)
	dir, err := os.MkdirTemp("", "goefun-")
	检查示例错误(err)
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	out, err := os.Create(file)
	检查示例错误(err)
	defer out.Close()
	检查示例错误(码.E写到接口(256, out))
	info, err := out.Stat()
	检查示例错误(err)
	fmt.Println(info.Size() > 0)
	// Output:
	// true
}

// 确认反色会改变终端文本。
func ExampleE二维码类_E取图像文本() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E取图像文本(true) != 码.E取图像文本(false))
	// Output:
	// true
}

// 确认反色会改变终端文本。
func ExampleE二维码类_E取小图像文本() {
	码, err := qrcode.E二维码类{}.E创建("GoEfun", qrcode.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E取小图像文本(true) != 码.E取小图像文本(false))
	// Output:
	// true
}

// 检查示例错误 让示例在操作失败时报告原始错误并停止。
func 检查示例错误(err error) {
	if err != nil {
		panic(err)
	}
}
