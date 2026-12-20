package encrypt

import "errors"

// 分组填充 复制正文并用填充长度补齐最后一块。已对齐的正文会再补一整块。
func 分组填充(src []byte, size int) []byte {
	n := size - len(src)%size
	out := make([]byte, len(src)+n)
	copy(out, src)
	for i := len(src); i < len(out); i++ {
		out[i] = byte(n)
	}
	return out
}

// 去分组填充 核对末尾每个填充字节并返回正文，空输入或填充不完整时返回错误。
func 去分组填充(src []byte, size int) ([]byte, error) {
	if len(src) == 0 {
		return nil, errors.New("invalid padding")
	}
	n := int(src[len(src)-1])
	if n == 0 || n > size || n > len(src) {
		return nil, errors.New("invalid padding")
	}
	for _, b := range src[len(src)-n:] {
		if int(b) != n {
			return nil, errors.New("invalid padding")
		}
	}
	return src[:len(src)-n], nil
}
