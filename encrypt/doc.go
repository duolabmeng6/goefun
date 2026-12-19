// Package encrypt 封装校验和、摘要和既有对称加密格式的读写。
//
// CRC-32、MD5 和 SHA-1 只用于非对抗场景的数据校验。DES 已过时，
// 本包的 AES 模式也不提供消息认证。新协议应选择带认证的标准方案，例如 [crypto/cipher.NewGCM]。
package encrypt
