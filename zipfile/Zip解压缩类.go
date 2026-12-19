package zipfile

import (
	"io"

	"github.com/duolabmeng6/goefun/v3/file"

	"github.com/gogf/gf/v2/encoding/gcompress"
)

// Zip压缩到文件 将第一个参数指定的文件或目录打包，第二个参数为输出 ZIP 文件路径。
//
// 可选前缀用于包内路径。函数先在系统临时目录写入，最后移动文件。返回值不包含关闭或移动错误，应核实目标文件。
func Zip压缩到文件(压缩包路径, 目标目录 string, 路径前缀 ...string) error {
	writer, 临时文件, err := file.E取临时文件名("")
	if err != nil {
		return err
	}
	err = gcompress.ZipPathWriter(压缩包路径, writer, 路径前缀...)
	writer.Close()
	file.E移动文件(临时文件, 目标目录)
	return err
}

// Zip压缩到io 将指定文件或目录以 ZIP 格式写入非 nil 的 writer，失败时返回错误。
//
// 多个输入路径用逗号分隔，可选前缀用于包内路径。调用者负责管理输出流。
func Zip压缩到io(压缩包路径 string, writer io.Writer, 路径前缀 ...string) error {
	return gcompress.ZipPathWriter(压缩包路径, writer, 路径前缀...)
}

// Zip解压从文件 将可信的 ZIP 文件解压到指定目录。可选前缀限定包内路径，解压失败时返回错误，可能已写出部分内容。
func Zip解压从文件(压缩包路径, 目标目录 string, 路径前缀 ...string) error {
	return gcompress.UnZipFile(压缩包路径, 目标目录, 路径前缀...)
}

// Zip解压从数据 将内存中的可信 ZIP 数据解压到指定目录。可选前缀限定包内路径，格式错误或写入失败时返回错误。
func Zip解压从数据(data []byte, 目标目录 string, 路径前缀 ...string) error {
	return gcompress.UnZipContent(data, 目标目录, 路径前缀...)
}
