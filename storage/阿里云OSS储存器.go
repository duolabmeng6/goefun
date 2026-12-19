package storage

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"sync"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/duolabmeng6/goefun/v3/convert"
	"github.com/duolabmeng6/goefun/v3/text"
)

// 阿里云OSS储存器 负责带路径前缀的对象存储操作。
type 阿里云OSS储存器 struct {
	互斥锁         sync.Mutex
	Oss         *oss.Client
	阿里云OSS储存器配置 阿里云OSS储存器配置
}

// 阿里云OSS储存器配置 保存空间、访问凭据与路径前缀。
type 阿里云OSS储存器配置 struct {
	Bucket          string `json:"bucket"`
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	PathPrefix      string `json:"path_prefix"` //保存路径的前缀 例如 upload/
	OssConfig       *oss.Config
}

// New阿里云OSS储存器 根据配置创建阿里云 OSS 客户端并补齐对象前缀末尾的斜线。客户端初始化失败时会 panic。
//
// 配置类型目前仅在包内可见。包内示例使用本地服务，配置中不要放入真实凭据。
func New阿里云OSS储存器(阿里云OSS储存器配置 阿里云OSS储存器配置) *阿里云OSS储存器 {
	client, err := oss.New(阿里云OSS储存器配置.Endpoint, 阿里云OSS储存器配置.AccessKeyID, 阿里云OSS储存器配置.AccessKeySecret)
	if err != nil {
		panic(err)
	}
	//检查路径后缀是否有 / 如果没有则加上
	if text.E取文本右边(阿里云OSS储存器配置.PathPrefix, 1) != "/" {
		阿里云OSS储存器配置.PathPrefix = 阿里云OSS储存器配置.PathPrefix + "/"
	}

	return &阿里云OSS储存器{
		互斥锁:         sync.Mutex{},
		Oss:         client,
		阿里云OSS储存器配置: 阿里云OSS储存器配置,
	}
}

// Put 将值转换为字节，上传到带配置前缀的对象键。获取存储桶或写入失败时返回错误。
func (fc *阿里云OSS储存器) Put(key string, data interface{}) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return err
	}
	// 上传文件。
	数据 := convert.E到字节集(data)
	err = bucket.PutObject(fc.阿里云OSS储存器配置.PathPrefix+key, bytes.NewReader(数据))
	if err != nil {
		return err
	}
	return nil
}

// Get 读取对象全部内容并关闭响应体。获取存储桶、下载或读取失败时返回错误。
func (fc *阿里云OSS储存器) Get(key string) ([]byte, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return nil, err
	}
	// 下载文件到流。
	body, err := bucket.GetObject(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	数据, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	return 数据, err
}

// Delete 删除带配置前缀的对象，返回获取存储桶或删除时的错误。
func (fc *阿里云OSS储存器) Delete(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return err
	}
	// 删除文件。
	err = bucket.DeleteObject(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return err
	}
	return nil
}

// Move 先复制对象再删除源对象，成功返回 true。操作并非原子操作，删除失败时可能保留两个对象。
func (fc *阿里云OSS储存器) Move(key string, tokey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return false, err
	}
	// 移动文件。
	_, err = bucket.CopyObject(fc.阿里云OSS储存器配置.PathPrefix+key, fc.阿里云OSS储存器配置.PathPrefix+tokey)
	if err != nil {
		return false, err
	}
	// 删除文件
	err = bucket.DeleteObject(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Copy 在同一存储桶内复制对象，成功时返回 true，失败返回 false 和错误。
func (fc *阿里云OSS储存器) Copy(key string, tokey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return false, err
	}
	// 移动文件。
	_, err = bucket.CopyObject(fc.阿里云OSS储存器配置.PathPrefix+key, fc.阿里云OSS储存器配置.PathPrefix+tokey)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Exists 查询对象是否存在。请先检查错误，区分不存在和查询失败。
func (fc *阿里云OSS储存器) Exists(key string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return false, err
	}
	// 判断文件是否存在。
	found, err := bucket.IsObjectExist(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return false, err
	}
	return found, nil
}

// Size 从对象元数据的 Content-Length 读取字节数，查询或解析失败时返回错误。
func (fc *阿里云OSS储存器) Size(key string) (int64, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return 0, err
	}
	// 获取文件基本信息。
	props, err := bucket.GetObjectMeta(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return 0, err
	}
	size, err := strconv.ParseInt(props.Get("content-length"), 10, 64)
	if err != nil {
		return 0, err
	}
	return size, nil
}

// List 返回指定前缀下第一页对象的相对键名。移除配置的路径前缀后返回，不自动翻页。
func (fc *阿里云OSS储存器) List(key string) ([]string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	keys := []string{}

	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return keys, err
	}
	// 获取文件列表。
	marker := oss.Marker("")
	prefix := oss.Prefix(fc.阿里云OSS储存器配置.PathPrefix + key)
	lsRes, err := bucket.ListObjectsV2(marker, prefix)
	if err != nil {
		return keys, err
	}

	for _, object := range lsRes.Objects {
		// object.Key 替换 PathPrefix 为空
		object.Key = strings.Replace(object.Key, fc.阿里云OSS储存器配置.PathPrefix, "", 1)
		keys = append(keys, object.Key)
	}
	return keys, nil
}

// MimeType 返回对象元数据中的 Content-Type。查询失败返回错误，缺少该字段时返回空串。
func (fc *阿里云OSS储存器) MimeType(key string) (string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	// 创建存储空间。
	bucket, err := fc.Oss.Bucket(fc.阿里云OSS储存器配置.Bucket)
	if err != nil {
		return "", err
	}
	// 获取文件基本信息。
	props, err := bucket.GetObjectMeta(fc.阿里云OSS储存器配置.PathPrefix + key)
	if err != nil {
		return "", err
	}
	return props.Get("content-type"), nil

}
