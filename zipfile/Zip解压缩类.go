package zipfile

import (
	"io"
	"os"

	"github.com/gogf/gf/v2/encoding/gcompress"
)

// Zip压缩到文件 将第一个参数指定的文件或目录打包，第二个参数为输出 ZIP 文件路径。
//
// 多个输入路径用逗号分隔，可选前缀用于包内路径。归档在系统临时目录写入并关闭成功后才移至目标路径。
// 打包、关闭或移动失败时返回错误，保留原目标文件。跨文件系统移动可能失败。
func Zip压缩到文件(压缩包路径, 目标目录 string, 路径前缀 ...string) error {
	writer, err := os.CreateTemp("", "")
	if err != nil {
		return err
	}
	err = Zip压缩到io(压缩包路径, writer, 路径前缀...)
	if closeErr := writer.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(writer.Name(), 目标目录)
	}
	if err != nil {
		os.Remove(writer.Name())
	}
	return err
}

// Zip压缩到io 将指定文件或目录以 ZIP 格式写入非 nil 的 writer，失败时返回错误。
//
// 多个输入路径用逗号分隔，可选前缀用于包内路径。调用者负责管理输出流，失败时可能已写入部分数据。
func Zip压缩到io(压缩包路径 string, writer io.Writer, 路径前缀 ...string) error {
	w := &zipOutput{dst: writer}
	if err := gcompress.ZipPathWriter(压缩包路径, w, 路径前缀...); err != nil {
		return err
	}
	return w.err
}

// zipOutput 记录写入错误，因为 gcompress 在关闭 ZIP 时忽略了最后一次写入的错误。
type zipOutput struct {
	dst io.Writer
	err error
}

// Write 将数据写入目标流，保留首次错误。短写且没有返回错误时报告 [io.ErrShortWrite]。
func (w *zipOutput) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	if n < len(p) && err == nil {
		err = io.ErrShortWrite
	}
	if w.err == nil {
		w.err = err
	}
	return n, err
}

// Zip解压从文件 将可信的 ZIP 文件解压到指定目录。可选前缀限定包内路径，解压失败时返回错误，可能已写出部分内容。
func Zip解压从文件(压缩包路径, 目标目录 string, 路径前缀 ...string) error {
	return gcompress.UnZipFile(压缩包路径, 目标目录, 路径前缀...)
}

// Zip解压从数据 将内存中的可信 ZIP 数据解压到指定目录。可选前缀限定包内路径，格式错误或写入失败时返回错误。
func Zip解压从数据(data []byte, 目标目录 string, 路径前缀 ...string) error {
	return gcompress.UnZipContent(data, 目标目录, 路径前缀...)
}
