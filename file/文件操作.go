// Copyright 2023 The duolabmeng6 Authors. All rights reserved.
// license that can be found in the LICENSE file.

package file

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/duolabmeng6/goefun/v3/convert"
)

// E读入文件 读取文件的全部字节。打开失败时返回 nil，读取中途出错时可能只返回部分内容。
//
// 函数忽略读取错误。需要区分失败和空文件时请使用 [os.ReadFile]。
func E读入文件(文件名 string) []byte {
	data, _ := os.ReadFile(文件名)
	return data
}

// E写到文件 将数据写入指定文件。文件不存在时创建，已存在时覆盖原内容。
//
// 父目录不存在时，函数会尝试创建所需的目录。写入成功返回 nil，失败返回错误。
// 写入中途出错时，文件可能只包含部分数据。
//
// 要读取写入的文本，参见 [E读入文本]。要在文件末尾添加一行文本，参见 [E文件追加文本]。
func E写到文件(文件名 string, 欲写入文件的数据 []byte) error {
	if err := os.MkdirAll(filepath.Dir(文件名), 0755); err != nil {
		return err
	}
	return os.WriteFile(文件名, 欲写入文件的数据, 0666)
}

// E取当前目录 返回进程当前工作目录的绝对路径。获取失败时记录日志并返回空串。
func E取当前目录() string {
	dir, err := os.Getwd()
	if err != nil {
		log.Printf("func:%s file:%s err:%s", "E取当前目录", "文件操作.go", err)
		return ""
	}
	return dir
}

// E置当前目录 修改整个进程的工作目录，失败时返回错误。
//
// 其他协程的相对路径也会受到影响。临时切换时请先用 [E取当前目录] 保存原目录。
func E置当前目录(目录 string) error {
	return os.Chdir(目录)
}

// E创建目录 新建一层目录。目录已存在或父目录不存在时返回错误。多级创建请用 [E创建目录多级]。
func E创建目录(欲创建的目录名称 string) error {
	return os.Mkdir(欲创建的目录名称, os.ModePerm)
}

// E删除目录 递归删除指定路径及其所有内容，目标不存在时返回 nil。
//
// 若路径指向文件，也会删除该文件。操作不可撤销，出错前可能已删除部分内容。
func E删除目录(欲删除的目录名称 string) error {
	return os.RemoveAll(欲删除的目录名称)
}

// E复制文件 将源文件内容写入目标文件，返回打开或复制时的错误。
//
// 目标目录必须已存在。目标内容会被完整替换。源与目标指向同一文件时返回错误。
func E复制文件(被复制的文件名 string, 复制到的文件名 string) error {
	src, err := os.Open(被复制的文件名)
	if err != nil {
		return err
	}
	defer src.Close()

	srcInfo, err := src.Stat()
	if err != nil {
		return err
	}
	if !srcInfo.Mode().IsRegular() {
		return os.ErrInvalid
	}
	dst, err := os.OpenFile(复制到的文件名, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	dstInfo, err := dst.Stat()
	if err != nil {
		dst.Close()
		return err
	}
	if !dstInfo.Mode().IsRegular() || os.SameFile(srcInfo, dstInfo) {
		dst.Close()
		return os.ErrInvalid
	}
	if err = dst.Truncate(0); err == nil {
		_, err = io.Copy(dst, src)
	}
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	return err
}

// E移动文件 通过 [os.Rename] 移动文件，目标目录必须已存在。跨文件系统移动可能失败。
func E移动文件(被移动的文件 string, 移动到的位置 string) error {
	return os.Rename(被移动的文件, 移动到的位置)
}

// E删除文件 删除单个文件或空目录。目标不存在、目录非空等情况下返回错误。
func E删除文件(欲删除的文件名 string) error {
	return os.Remove(欲删除的文件名)
}

// E文件更名 通过 [os.Rename] 重命名文件或目录，失败时返回错误。目标已存在时的行为取决于操作系统。
func E文件更名(欲更名的原文件或目录名 string, 欲更改为的现文件或目录名 string) error {
	return os.Rename(欲更名的原文件或目录名, 欲更改为的现文件或目录名)
}

// E文件是否存在 报告能否取得指定文件或目录的状态。目标不存在或状态查询失败时返回 false。
func E文件是否存在(欲测试的文件名称 string) bool {
	_, err := os.Stat(欲测试的文件名称)
	return err == nil
}

// E取文件尺寸 返回文件的字节数，获取状态失败时返回 -1。
func E取文件尺寸(文件名 string) int64 {
	f, err := os.Stat(文件名)
	if err != nil {
		return -1
	}
	return f.Size()
}

// E取临时文件名 在指定目录创建并打开临时文件，目录为空时使用系统临时目录。
//
// 调用者负责关闭并删除文件。创建失败时返回 nil、空串和原始错误。
func E取临时文件名(目录名 string) (f *os.File, filepath string, err error) {
	f, err = os.CreateTemp(目录名, "")
	if err != nil {
		return nil, "", err
	}
	return f, f.Name(), nil
}

// E复制目录 递归复制源目录的内容，并按需创建目标目录。首次遇到错误时停止，保留已复制的内容。
//
// 目标目录位于源目录内或与源目录相同时拒绝复制。已有文件的覆盖规则见 [E复制文件]。
// 目录树和符号链接必须可信，复制期间不要更换路径指向。
func E复制目录(被复制的目录名称 string, 复制到的目录名称 string) error {
	src, err := os.Lstat(被复制的目录名称)
	if err != nil {
		return err
	}
	if !src.IsDir() || 复制到的目录名称 == "" {
		return os.ErrInvalid
	}
	复制到的目录名称 = filepath.Clean(复制到的目录名称)
	if err := 检查目标目录(src, 复制到的目录名称); err != nil {
		return err
	}
	if err := os.MkdirAll(复制到的目录名称, 0755); err != nil {
		return err
	}
	return filepath.Walk(被复制的目录名称, func(name string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(被复制的目录名称, name)
		if err != nil {
			return err
		}
		dst := filepath.Join(复制到的目录名称, rel)
		if info.IsDir() {
			return os.MkdirAll(dst, info.Mode())
		}
		return E复制文件(name, dst)
	})
}

// 检查目标目录 沿目标已有部分的真实路径逐层核对文件身份，避免把复制出来的内容反复复制。
func 检查目标目录(src os.FileInfo, target string) error {
	dir, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	for {
		resolved, err := filepath.EvalSymlinks(dir)
		if err == nil {
			dir = resolved
			break
		}
		if !os.IsNotExist(err) || dir == filepath.Dir(dir) {
			return err
		}
		dir = filepath.Dir(dir)
	}
	for {
		info, err := os.Stat(dir)
		if err != nil {
			return err
		}
		if os.SameFile(src, info) {
			return os.ErrInvalid
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// E路径合并 以斜线拼接并清理路径片段，忽略空片段。没有非空片段时返回空串。
func E路径合并(elem ...string) string {
	return path.Join(elem...)
}

// E创建目录多级 新建路径中缺少的各级目录。目标已是目录时返回 nil，任一层为普通文件时返回错误。
func E创建目录多级(欲创建的目录名称 string) error {
	return os.MkdirAll(欲创建的目录名称, os.ModePerm)
}

// E文件枚举 将匹配的文件追加到 files 指向的切片，读取目录失败时返回错误。
//
// 文件名参数按竖线分隔多个区分大小写的后缀，例如 .txt|.jpg。全为空白时匹配所有文件。
//
// 最后两个参数分别控制是否附带路径和是否递归。files 必须非 nil，已有条目不会被清空。
func E文件枚举(欲寻找的目录 string, 欲寻找的文件名 string, files *[]string, 是否带路径 bool, 是否遍历子目录 bool) error {
	suffixes := strings.Split(欲寻找的文件名, "|")
	nonempty := suffixes[:0]
	for _, suffix := range suffixes {
		if strings.TrimSpace(suffix) != "" {
			nonempty = append(nonempty, suffix)
		}
	}
	return 枚举目录(欲寻找的目录, files, 是否带路径, 是否遍历子目录, false, nonempty)
}

// E目录枚举子目录 将下级目录名追加到非 nil 的切片指针所指的切片，读取目录失败时返回错误。
//
// 最后两个参数分别控制是否附带父路径和是否递归。结果保留已有条目，不含普通文件。
func E目录枚举子目录(父文件夹路径 string, 子目录数组 *[]string, 是否带路径 bool, 是否继续向下枚举 bool) error {
	return 枚举目录(父文件夹路径, 子目录数组, 是否带路径, 是否继续向下枚举, true, nil)
}

// 枚举目录 以文件名顺序深度优先遍历。入口只解析一次过滤条件，递归时复用。
func 枚举目录(dir string, out *[]string, full, recursive, dirs bool, suffixes []string) error {
	if out == nil {
		return os.ErrInvalid
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if dirs || !strings.HasSuffix(dir, "/") {
		dir += "/"
	}
	for _, entry := range entries {
		name := entry.Name()
		location := dir + name
		if entry.IsDir() == dirs && 后缀匹配(name, suffixes) {
			if full {
				name = location
			}
			*out = append(*out, name)
		}
		if recursive && entry.IsDir() {
			if err := 枚举目录(location, out, full, true, dirs, suffixes); err != nil {
				return err
			}
		}
	}
	return nil
}

// 后缀匹配 使用原有的区分大小写规则，空列表允许任意文件名。
func 后缀匹配(name string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return len(suffixes) == 0
}

// E文件取文件名 取本机路径的最后一段。第二个参数为 false 时移除最后一个扩展名。
// 路径末尾有分隔符时按目录处理，保留目录名中的点及其后缀。
func E文件取文件名(路径 string, 是否需要后缀 bool) string {
	if 是否需要后缀 {
		return filepath.Base(路径)
	}
	return strings.TrimSuffix(filepath.Base(路径), filepath.Ext(路径))
}

// E文件路径合并处理 用斜线连接并清理各段路径。结果与 [E路径合并] 相同。
func E文件路径合并处理(elem ...string) string {
	return path.Join(elem...)
}

// E文件取父目录 返回斜线路径除最后一段外的目录。空路径或无目录部分时返回一个点号。
func E文件取父目录(dirpath string) string {
	return path.Dir(dirpath)
}

// E文件取扩展名 返回最后一段路径中从末个点号开始的扩展名，包含点号。没有点号时返回空串。
func E文件取扩展名(filepath string) string {
	return path.Ext(filepath)
}

// E文件删除 删除文件或空目录，成功返回 true。需要错误详情时使用 [E删除文件]。
func E文件删除(欲删除的文件名 string) bool {
	return E删除文件(欲删除的文件名) == nil
}

// E文件写出 用 convert.E到字节集 转换数据，尝试创建缺少的父目录并覆盖写入文件，返回写入错误。
func E文件写出(文件名 string, 欲写入文件的数据 interface{}) error {
	return E写到文件(文件名, convert.E到字节集(欲写入文件的数据))
}

// E文件追加文本 在文件末尾添加一段文本和 CRLF 换行符，返回写入错误。
//
// 文件不存在时尝试创建父目录和文件。已有内容保持不变。
func E文件追加文本(文件名 string, 欲追加的文本 string) error {
	if err := os.MkdirAll(filepath.Dir(文件名), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(文件名, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	_, err = f.WriteString(欲追加的文本 + "\r\n")
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// E文件保存 将数据转为字节并与现有文件比较，内容不同时覆盖写入。
//
// 文件不存在时尝试创建。读取现有文件失败时返回错误，不改写原内容。
func E文件保存(文件名 string, 欲写入文件的数据 any) error {
	data, err := os.ReadFile(文件名)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	b := convert.E到字节集(欲写入文件的数据)
	if err == nil && bytes.Equal(data, b) {
		return nil
	}
	return E写到文件(文件名, b)
}

// E取文件Mime 用文件开头最多 512 字节推测 MIME 类型，打开或读取失败时返回空串。
//
// 仅使用实际读到的字节。空文件返回空串。
func E取文件Mime(文件路径 string) string {
	file, err := os.Open(文件路径)
	if err != nil {
		return ""
	}
	defer file.Close()
	buffer, err := io.ReadAll(io.LimitReader(file, 512))
	if err != nil || len(buffer) == 0 {
		return ""
	}
	return http.DetectContentType(buffer)
}

// E路径取目录 返回斜线路径除最后一个元素外的清理结果。空路径返回一个点号，根目录返回斜线。
func E路径取目录(路径 string) string {
	return path.Dir(路径)
}

// E路径取基本部分 忽略末尾的斜线后返回路径的最后一段。空路径返回一个点号，根目录返回斜线。
func E路径取基本部分(路径 string) string {
	return path.Base(路径)
}

// E路径连接 忽略空片段，以斜线拼接并清理路径。没有非空片段时返回空串。
func E路径连接(元素 ...string) string {
	return path.Join(元素...)
}

// E路径清理 按斜线路径规则合并重复分隔符，处理当前目录和上级目录标记。
//
// 空路径返回一个点号。只进行字符串运算，不访问文件系统或解析符号链接。
func E路径清理(路径 string) string {
	return path.Clean(路径)
}

// E路径取扩展名 取最后一个路径元素从末个点号开始的后缀，包含点号。没有扩展名时返回空串。
func E路径取扩展名(路径 string) string {
	return path.Ext(路径)
}

// E路径是否为绝对路径 报告路径是否以斜线开头。不会将 Windows 盘符视为根目录。
func E路径是否为绝对路径(路径 string) bool {
	return path.IsAbs(路径)
}

// E路径是否匹配 按 [path.Match] 的规则匹配整个名称。模式语法无效时可返回错误。
//
// 星号匹配零个或多个非斜线字符，问号匹配一个非斜线字符。
func E路径是否匹配(模式, 名称 string) (bool, error) {
	return path.Match(模式, 名称)
}
