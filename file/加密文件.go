package file

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"io"
	"os"
)

const (
	密文标记   = "GoEfun\x01\x00"
	尾部长度   = 16 + 4 + len(密文标记)
	加密文件容量 = 64 << 20
)

type 文件保护 struct {
	算法   cipher.AEAD
	明文区  int
	尾部   [尾部长度]byte
	写入失败 bool
}

// E打开加密文件 用 AES-256-GCM 打开 GoEfun 格式的文件，返回文件号。失败返回 0。
//
// 传入随机生成并安全保存的 32 字节密钥，或从 16 字节随机盐派生密钥的函数。
// 口令用法见 file/secure 包。明文区长度默认 0，指定后前若干字节只验证完整性。
// 重新打开时须提供相同密钥和明文区长度。即使使用 [E重写]，也要先通过验证。
//
// 此格式与旧版易语言加密文件不互通。单个文件最多 64 MiB，打开时整体载入内存，
// 每次编辑重新加密并写回。可同时只读打开，写入需要独占读写权限。
// 重要数据请先备份，磁盘故障或写入中断可能使文件无法通过验证。
func E打开加密文件[T [32]byte | func([16]byte) [32]byte](文件名 string, 打开方式, 共享方式 int, 密钥 T, 明文区长度 ...int) int {
	if len(明文区长度) > 1 || 打开方式 < E读入 || 打开方式 > E改读 || 共享方式 < E无限制 || 共享方式 > E禁止读写 {
		return 0
	}
	p := &文件保护{}
	if len(明文区长度) > 0 {
		p.明文区 = 明文区长度[0]
	}
	if p.明文区 < 0 || p.明文区 > 加密文件容量 {
		return 0
	}
	salt, ok := 读取文件盐(文件名, p.明文区)
	if !ok {
		return 0
	}
	// 派生函数可能耗时或再次调用文件 API，不在文件表锁内执行。
	var key [32]byte
	switch k := any(密钥).(type) {
	case [32]byte:
		key = k
	case func([16]byte) [32]byte:
		if k == nil {
			return 0
		}
		key = k(salt)
	}
	if key == [32]byte{} {
		return 0
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return 0
	}
	p.算法, err = cipher.NewGCM(block)
	if err != nil {
		return 0
	}
	copy(p.尾部[:], salt[:])
	binary.LittleEndian.PutUint32(p.尾部[16:], uint32(p.明文区))
	copy(p.尾部[20:], 密文标记)
	if 打开方式 == E读入 {
		共享方式 = 1 + ((共享方式 - 1) | (E禁止写 - 1))
	} else {
		共享方式 = E禁止读写
	}
	return 打开磁盘(文件名, 打开方式, 共享方式, p)
}

// 读取文件盐 对已有文件预读盐和格式信息。正式打开后会核对整个尾部和认证标签。
func 读取文件盐(路径 string, 明文区 int) (salt [16]byte, ok bool) {
	info, err := os.Stat(路径)
	if err != nil && !os.IsNotExist(err) {
		return salt, false
	}
	if info != nil && !info.Mode().IsRegular() {
		return salt, false
	}
	if info == nil || info.Size() == 0 {
		_, err = rand.Read(salt[:])
		return salt, err == nil
	}
	if info.Size() < int64(尾部长度) || info.Size() > int64(加密文件容量+尾部长度+28) {
		return salt, false
	}
	f, err := os.Open(路径)
	if err != nil {
		return salt, false
	}
	defer f.Close()
	var tail [尾部长度]byte
	if _, err = f.ReadAt(tail[:], info.Size()-int64(尾部长度)); err != nil {
		return salt, false
	}
	if string(tail[20:]) != 密文标记 || binary.LittleEndian.Uint32(tail[16:]) != uint32(明文区) {
		return salt, false
	}
	copy(salt[:], tail[:])
	return salt, true
}

// 加载密文 在任何截断操作之前验证整个原文件。空文件首次写入时也有认证标签。
func (h *打开项) 加载密文(清空 bool) bool {
	p := h.保护
	size, err := h.磁盘.Stat()
	if err != nil {
		return false
	}
	if size.Size() == 0 {
		return h.权限&E写出 != 0 && h.保存密文()
	}
	payload := size.Size() - int64(尾部长度+p.算法.Overhead()+p.算法.NonceSize())
	if payload < 0 || payload > 加密文件容量 {
		return false
	}
	raw := make([]byte, size.Size())
	if _, err := h.磁盘.ReadAt(raw, 0); err != nil {
		return false
	}
	body, tail := raw[:len(raw)-尾部长度], raw[len(raw)-尾部长度:]
	if !bytes.Equal(tail, p.尾部[:]) {
		return false
	}
	plain := p.明文区
	if int(payload) < plain {
		plain = int(payload)
	}
	prefix := body[:plain]
	end := plain + p.算法.NonceSize()
	aad := append(append([]byte(nil), prefix...), tail...)
	content, err := p.算法.Open(nil, body[plain:end], body[end:], aad)
	if err != nil {
		return false
	}
	if 清空 {
		return h.保存密文()
	}
	h.内存 = append(prefix, content...)
	return true
}

// 保存密文 每次写入生成新随机数，以明文区和尾部作为附加认证数据。
func (h *打开项) 保存密文() bool {
	p := h.保护
	prefix := p.明文区
	if len(h.内存) < prefix {
		prefix = len(h.内存)
	}
	extra := p.算法.NonceSize() + p.算法.Overhead() + 尾部长度
	raw := make([]byte, prefix+p.算法.NonceSize(), len(h.内存)+extra)
	copy(raw, h.内存[:prefix])
	nonce := raw[prefix:]
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return false
	}
	aad := append(append([]byte(nil), raw[:prefix]...), p.尾部[:]...)
	raw = p.算法.Seal(raw, nonce, h.内存[prefix:], aad)
	raw = append(raw, p.尾部[:]...)
	if _, err := h.磁盘.WriteAt(raw, 0); err != nil || h.磁盘.Truncate(int64(len(raw))) != nil || h.磁盘.Sync() != nil {
		p.写入失败 = true
		return false
	}
	return true
}
