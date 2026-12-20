//go:build !linux || !amd64 || purego || asan || msan

package utf8scan

import "unicode/utf8"

// Valid 判断 data 是否为合法的 UTF-8。只在调用期间读取 data，不保留引用。
func Valid(data []byte) bool { return utf8.Valid(data) }

// ValidString 判断 s 是否为合法的 UTF-8。
func ValidString(s string) bool { return utf8.ValidString(s) }
