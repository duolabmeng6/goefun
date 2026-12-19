package encrypt_test

import (
	"crypto/aes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duolabmeng6/goefun/v3/encrypt"
	"github.com/gogf/gf/crypto/gdes"
)

// 按八位十六进制显示 IEEE 校验值。
func ExampleCrc32加密() {
	fmt.Printf("%08x\n", encrypt.Crc32加密("123456789"))
	// Output:
	// cbf43926
}

// 核对短文本的既有摘要。
func ExampleMd5加密() {
	sum, err := encrypt.Md5加密("abc")
	if err != nil {
		panic(err)
	}
	fmt.Println(sum)
	// Output:
	// 900150983cd24fb0d6963f7d28e17f72
}

// 核对临时文件的内容摘要。
func ExampleMd5加密从文件() {
	dir, err := os.MkdirTemp("", "digest-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "sample")
	if err = os.WriteFile(file, []byte("abc"), 0600); err != nil {
		panic(err)
	}
	sum, err := encrypt.Md5加密从文件(file)
	if err != nil {
		panic(err)
	}
	fmt.Println(sum)
	// Output:
	// 900150983cd24fb0d6963f7d28e17f72
}

// 核对短文本的既有摘要。
func ExampleSha1加密() {
	fmt.Println(encrypt.Sha1加密("abc"))
	// Output:
	// a9993e364706816aba3e25717850c26c9cd0d89d
}

// 核对临时文件的内容摘要。
func ExampleSha1加密从文件() {
	dir, err := os.MkdirTemp("", "digest-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "sample")
	if err = os.WriteFile(file, []byte("abc"), 0600); err != nil {
		panic(err)
	}
	sum, err := encrypt.Sha1加密从文件(file)
	if err != nil {
		panic(err)
	}
	fmt.Println(sum)
	// Output:
	// a9993e364706816aba3e25717850c26c9cd0d89d
}

// 只展示已有格式的密文长度。
func ExampleAes加密() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		panic(err)
	}
	data, err := encrypt.Aes加密([]byte("hello"), key, iv)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(data))
	// Output:
	// 16
}

// 使用本次生成的参数回读旧格式数据。
func ExampleAes解密() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		panic(err)
	}
	data, err := encrypt.Aes加密([]byte("hello"), key, iv)
	if err != nil {
		panic(err)
	}
	plain, err := encrypt.Aes解密(data, key, iv)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(plain))
	// Output:
	// hello
}

// 只展示已有格式的密文长度及补零字节数。
func ExampleAesCFB加密() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		panic(err)
	}
	var padding int
	data, err := encrypt.AesCFB加密([]byte("hello"), key, &padding, iv)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(data), padding)
	// Output:
	// 16 11
}

// 使用本次生成的参数回读旧格式数据。
func ExampleAesCFB解密() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		panic(err)
	}
	var padding int
	data, err := encrypt.AesCFB加密([]byte("hello"), key, &padding, iv)
	if err != nil {
		panic(err)
	}
	plain, err := encrypt.AesCFB解密(data, key, padding, iv)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(plain))
	// Output:
	// hello
}

// 只展示已有格式的密文长度。
func ExampleDesECB加密() {
	key := make([]byte, 8)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	data, err := encrypt.DesECB加密([]byte("hello"), key, gdes.PKCS5PADDING)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(data))
	// Output:
	// 8
}

// 使用本次生成的参数回读旧格式数据。
func ExampleDesECB解密() {
	key := make([]byte, 8)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	data, err := encrypt.DesECB加密([]byte("hello"), key, gdes.PKCS5PADDING)
	if err != nil {
		panic(err)
	}
	plain, err := encrypt.DesECB解密(data, key, gdes.PKCS5PADDING)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(plain))
	// Output:
	// hello
}
