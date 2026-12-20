package zipfile

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
)

// Zip压缩到文件 将第一个参数指定的文件或目录打包，第二个参数为输出 ZIP 文件路径。
//
// 输入路径和前缀规则见 [Zip压缩到io]。归档在系统临时目录写入并关闭成功后才移至目标路径。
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
// 多个输入路径用逗号分隔，空路径表示当前工作目录，遇到符号链接会打包其指向的内容。
// 找不到相对路径时会依次查找程序目录和可定位的主包源码目录。
// 目录默认保留目录名，可用首个前缀替换。调用者负责管理输出流，失败时可能已写入部分数据。
func Zip压缩到io(压缩包路径 string, writer io.Writer, 路径前缀 ...string) error {
	if writer == nil {
		return os.ErrInvalid
	}
	var output os.FileInfo
	if f, ok := writer.(*os.File); ok {
		var err error
		if output, err = f.Stat(); err != nil {
			return err
		}
	}
	prefix := firstPrefix(路径前缀)
	w := zip.NewWriter(zipOutput{writer})
	for _, name := range strings.Split(压缩包路径, ",") {
		if err := addPath(w, strings.TrimSpace(name), prefix, output); err != nil {
			w.Close()
			return err
		}
	}
	return w.Close()
}

// zipOutput 检查输出流是否写满，避免无错误的短写被当作成功。
type zipOutput struct {
	dst io.Writer
}

// Write 将数据写入目标流，短写且没有返回错误时报告 [io.ErrShortWrite]。
func (w zipOutput) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	if n < len(p) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}

// firstPrefix 只取第一个可选前缀，保留空前缀的含义。
func firstPrefix(prefix []string) string {
	if len(prefix) > 0 {
		return prefix[0]
	}
	return ""
}

// Zip解压从文件 将可信的 ZIP 文件解压到指定目录，失败时返回错误，可能已写出部分内容。
//
// 只提取以首个前缀开头的成员，去掉该前缀后写入。目标目录不存在时会创建，无匹配时返回 nil。
// 拒绝越界路径及目标目录内的符号链接。解压期间不要并发替换目标目录或其内容。
func Zip解压从文件(压缩包路径, 目标目录 string, 路径前缀 ...string) error {
	r, err := zip.OpenReader(压缩包路径)
	if r != nil {
		defer r.Close()
	}
	if err != nil {
		return err
	}
	return extract(&r.Reader, 目标目录, firstPrefix(路径前缀))
}

// Zip解压从数据 将内存中的可信 ZIP 数据解压到指定目录，格式错误或写入失败时返回错误。
//
// 前缀匹配和目标目录限制与 [Zip解压从文件] 相同。失败时此前解压成功的文件会保留。
func Zip解压从数据(data []byte, 目标目录 string, 路径前缀 ...string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	return extract(r, 目标目录, firstPrefix(路径前缀))
}
