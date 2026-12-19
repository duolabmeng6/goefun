// Package zipfile 将文件或目录打包成 ZIP，也可以将可信的 ZIP 数据解压到指定目录。
//
// 写入文件可用 [Zip压缩到文件]，直接写入输出流可用 [Zip压缩到io]。
// [Zip解压从文件] 和 [Zip解压从数据] 出错时，目标目录内可能已有部分文件。
package zipfile
