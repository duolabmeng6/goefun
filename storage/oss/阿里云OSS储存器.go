package oss

import (
	"bytes"
	"io/fs"
	"strconv"
	"strings"
	"sync"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/httpbody"
)

// E阿里云OSS储存器 负责带路径前缀的对象存储操作。
type E阿里云OSS储存器 struct {
	互斥锁 sync.Mutex
	Oss *oss.Client
	配置  E配置
}

// E配置 保存空间、访问凭据与路径前缀。
type E配置 struct {
	Bucket          string `json:"bucket"`
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	PathPrefix      string `json:"path_prefix"` //保存路径的前缀 例如 upload/
}

// New阿里云OSS储存器 根据配置创建阿里云 OSS 客户端并补齐对象前缀末尾的斜线。客户端初始化失败时会 panic。
//
// 使用 [E配置] 指定端点、空间和凭据，不要将生产凭据写入源码。
func New阿里云OSS储存器(配置 E配置) *E阿里云OSS储存器 {
	client, err := oss.New(配置.Endpoint, 配置.AccessKeyID, 配置.AccessKeySecret)
	if err != nil {
		panic(err)
	}
	if 配置.PathPrefix != "" && !strings.HasSuffix(配置.PathPrefix, "/") {
		配置.PathPrefix += "/"
	}

	return &E阿里云OSS储存器{
		Oss: client,
		配置:  配置,
	}
}

// bucket 按当前客户端取得配置的存储桶。公开字段未初始化时返回错误。
func (fc *E阿里云OSS储存器) bucket() (*oss.Bucket, error) {
	if fc.Oss == nil {
		return nil, fs.ErrInvalid
	}
	return fc.Oss.Bucket(fc.配置.Bucket)
}

// Put 将值转换为字节，上传到带配置前缀的对象键。获取存储桶或写入失败时返回错误。
func (fc *E阿里云OSS储存器) Put(key string, data interface{}) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return err
	}
	return bucket.PutObject(fc.配置.PathPrefix+key, bytes.NewReader(convert.E到字节集(data)))
}

// Get 读取对象全部内容并关闭响应体。获取存储桶、下载或读取失败时返回错误。
func (fc *E阿里云OSS储存器) Get(key string) ([]byte, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return nil, err
	}
	res, err := bucket.DoGetObject(&oss.GetObjectRequest{ObjectKey: fc.配置.PathPrefix + key}, nil)
	if err != nil {
		return nil, err
	}
	defer res.Response.Close()
	length, err := strconv.ParseInt(res.Response.Headers.Get("Content-Length"), 10, 64)
	if err != nil {
		length = -1
	}
	data, err := httpbody.ReadAll(res.Response, length)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Delete 删除带配置前缀的对象，返回获取存储桶或删除时的错误。
func (fc *E阿里云OSS储存器) Delete(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return err
	}
	return bucket.DeleteObject(fc.配置.PathPrefix + key)
}

// Move 先复制对象再删除源对象，成功返回 true。源键与目标键相同时返回错误。操作并非原子操作，删除失败时可能保留两个对象。
func (fc *E阿里云OSS储存器) Move(key string, tokey string) (bool, error) {
	return fc.transfer(key, tokey, true)
}

// Copy 在同一存储桶内复制对象，成功时返回 true，失败返回 false 和错误。
func (fc *E阿里云OSS储存器) Copy(key string, tokey string) (bool, error) {
	return fc.transfer(key, tokey, false)
}

// transfer 在同一个临界区内复制对象，移动时只有复制成功才删除源键。
func (fc *E阿里云OSS储存器) transfer(key, to string, move bool) (bool, error) {
	if move && key == to {
		return false, fs.ErrInvalid
	}
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return false, err
	}
	prefix := fc.配置.PathPrefix
	_, err = bucket.CopyObject(prefix+key, prefix+to)
	if err == nil && move {
		err = bucket.DeleteObject(prefix + key)
	}
	return err == nil, err
}

// Exists 查询对象是否存在。请先检查错误，区分不存在和查询失败。
func (fc *E阿里云OSS储存器) Exists(key string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return false, err
	}
	found, err := bucket.IsObjectExist(fc.配置.PathPrefix + key)
	return found && err == nil, err
}

// metadata 从同一对象的元数据中读取指定的响应头。
func (fc *E阿里云OSS储存器) metadata(key, header string) (string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return "", err
	}
	props, err := bucket.GetObjectMeta(fc.配置.PathPrefix + key)
	if err != nil {
		return "", err
	}
	return props.Get(header), nil
}

// Size 从对象元数据的 Content-Length 读取字节数，查询或解析失败时返回错误。
func (fc *E阿里云OSS储存器) Size(key string) (int64, error) {
	length, err := fc.metadata(key, "Content-Length")
	if err != nil {
		return 0, err
	}
	size, err := strconv.ParseInt(length, 10, 64)
	if err != nil {
		return 0, err
	}
	return size, nil
}

// List 返回指定前缀下第一页对象的相对键名。移除配置的路径前缀后返回，不自动翻页。
func (fc *E阿里云OSS储存器) List(key string) ([]string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	bucket, err := fc.bucket()
	if err != nil {
		return []string{}, err
	}
	prefix := fc.配置.PathPrefix
	res, err := bucket.ListObjectsV2(oss.Marker(""), oss.Prefix(prefix+key))
	if err != nil {
		return []string{}, err
	}
	keys := make([]string, len(res.Objects))
	for i, obj := range res.Objects {
		keys[i] = strings.TrimPrefix(obj.Key, prefix)
	}
	return keys, nil
}

// MimeType 返回对象元数据中的 Content-Type。查询失败返回错误，缺少该字段时返回空串。
func (fc *E阿里云OSS储存器) MimeType(key string) (string, error) {
	return fc.metadata(key, "Content-Type")
}
