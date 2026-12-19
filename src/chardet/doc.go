// Package chardet 根据字节样本推测字符编码，并提供读取和写入时的编码转换。
//
// 识别结果是候选名称。已知源编码时应直接使用 [Codec] 中的键。
// 带字节顺序标记时请注意 [Mostlike] 的名称差异。
package chardet
