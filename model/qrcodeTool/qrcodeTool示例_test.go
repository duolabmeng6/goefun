package qrcodeTool_test

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v2/model/qrcodeTool"
)

// 在内存中生成 PNG 并查看图像边长。
func ExampleE二维码工具类_E生成二维码() {
	工具 := qrcodeTool.E二维码工具类{}
	data, err := 工具.E生成二维码("GoEfun", 256, qrcodeTool.E中级)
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
	工具 := qrcodeTool.E二维码工具类{}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	if err := 工具.E生成并保存("GoEfun", 256, file, qrcodeTool.E中级); err != nil {
		panic(err)
	}
	in, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer in.Close()
	info, err := png.DecodeConfig(in)
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 指定背景和前景，保存后读取图像大小。
func ExampleE二维码工具类_E生成并保存2() {
	工具 := qrcodeTool.E二维码工具类{}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	if err := 工具.E生成并保存2("GoEfun", 256, file, color.White, color.Black, qrcodeTool.E中级); err != nil {
		panic(err)
	}
	in, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer in.Close()
	info, err := png.DecodeConfig(in)
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 输出二维码并检查文件中的 PNG 尺寸。
func ExampleE二维码类_E写出文件() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	if err := 码.E写出文件(256, file); err != nil {
		panic(err)
	}
	in, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer in.Close()
	info, err := png.DecodeConfig(in)
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width, info.Height)
	// Output:
	// 256 256
}

// 写入二维码，再打开文件识别原文。
func ExampleE二维码工具类_E识别二维码() {
	工具 := qrcodeTool.E二维码工具类{}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	if err := 工具.E生成并保存("GoEfun", 256, file, qrcodeTool.E中级); err != nil {
		panic(err)
	}
	in, err := os.Open(file)
	if err != nil {
		panic(err)
	}
	defer in.Close()
	内容, err := 工具.E识别二维码(in)
	if err != nil {
		panic(err)
	}
	fmt.Println(内容)
	// Output:
	// GoEfun
}

// 自动选择二维码版本。
func ExampleE二维码类_E创建() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E内容, 码.E纠错级别 == qrcodeTool.E中级)
	// Output:
	// GoEfun true
}

// 指定二维码版本 2。
func ExampleE二维码类_E创建2() {
	码, err := qrcodeTool.E二维码类{}.E创建2("GoEfun", 2, qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E内容, 码.E纠错级别 == qrcodeTool.E中级)
	// Output:
	// GoEfun true
}

// 检查二维码方阵的宽高是否相同。
func ExampleE二维码类_E取坐标数组() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	矩阵 := 码.E取坐标数组()
	fmt.Println(len(矩阵) > 0 && len(矩阵) == len(矩阵[0]))
	// Output:
	// true
}

// 检查输出的 PNG 格式头。
func ExampleE二维码类_E生成二维码() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%x\n", 码.E生成二维码(256)[:4])
	// Output:
	// 89504e47
}

// 将图像写入打开的文件。
func ExampleE二维码类_E写到接口() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "goefun-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "qr.png")
	out, err := os.Create(file)
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if err := 码.E写到接口(256, out); err != nil {
		panic(err)
	}
	info, err := out.Stat()
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Size() > 0)
	// Output:
	// true
}

// 确认反色会改变终端文本。
func ExampleE二维码类_E取图像文本() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E取图像文本(true) != 码.E取图像文本(false))
	// Output:
	// true
}

// 确认反色会改变终端文本。
func ExampleE二维码类_E取小图像文本() {
	码, err := qrcodeTool.E二维码类{}.E创建("GoEfun", qrcodeTool.E中级)
	if err != nil {
		panic(err)
	}
	fmt.Println(码.E取小图像文本(true) != 码.E取小图像文本(false))
	// Output:
	// true
}
