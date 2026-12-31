// Package charset 根据字节样本推测字符编码，并提供读取和写入时的编码转换。
//
// 识别结果是候选名称。已知源编码时应直接使用 [Codec] 中的键。
// 带字节顺序标记时，把 [Mostlike] 的结果和同一份预读字节一起传给 [NewReader]。
package charset
