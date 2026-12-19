package qiniu

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/storage"

	"github.com/duolabmeng6/goefun/v3/convert"
)

// E七牛KODO储存器 负责带路径前缀的对象存储操作。
type E七牛KODO储存器 struct {
	互斥锁 sync.Mutex
	配置  E配置
}

// E配置 保存空间、访问凭据与路径前缀。
type E配置 struct {
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	PathPrefix      string `json:"path_prefix"` //保存路径的前缀 例如 upload/

	Domain        string `json:"domain"`  // 包含协议的下载域名
	Private       bool   `json:"private"` // 是否为私有空间 真为私有空间 假为公开空间
	StorageConfig *storage.Config
}

// New七牛KODO储存器 创建七牛对象存储实例，补齐路径前缀末尾的斜线，创建时不会上传对象。
//
// 使用 [E配置] 指定空间、下载域名和凭据，不要将生产凭据写入源码。
func New七牛KODO储存器(配置 E配置) *E七牛KODO储存器 {

	//检查路径后缀是否有 / 如果没有则加上
	if 配置.PathPrefix != "" && !strings.HasSuffix(配置.PathPrefix, "/") {
		配置.PathPrefix = 配置.PathPrefix + "/"
	}

	return &E七牛KODO储存器{
		互斥锁: sync.Mutex{},
		配置:  配置,
	}
}

// getToken 为指定空间内的完整对象键生成上传凭证，不发出请求。
func (fc *E七牛KODO储存器) getToken(key string) string {
	putPolicy := storage.PutPolicy{
		Scope: fmt.Sprintf("%s:%s", fc.配置.Bucket, key),
	}
	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	upToken := putPolicy.UploadToken(mac)
	return upToken
}

// Put 将数据转为字节并上传到带前缀的对象键，返回七牛 SDK 的上传错误。调用期间持有实例锁。
func (fc *E七牛KODO储存器) Put(key string, data interface{}) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key
	数据 := convert.E到字节集(data)

	formUploader := storage.NewFormUploaderEx(fc.配置.StorageConfig, nil)
	ret := storage.PutRet{}
	putExtra := storage.PutExtra{}
	err := formUploader.Put(context.Background(), &ret, fc.getToken(key), key, bytes.NewReader(数据), int64(len(数据)), &putExtra)

	return err
}

// Get 读取配置域名下对象的全部内容，私有空间会生成一小时有效的下载地址。
//
// HTTP 状态码不在 200 至 299 之间时返回错误。
func (fc *E七牛KODO储存器) Get(key string) ([]byte, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key
	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)

	domain := fc.配置.Domain
	Url := ""
	if fc.配置.Private {
		// 私有空间访问
		deadline := time.Now().Add(time.Second * 3600).Unix() //1小时有效期
		Url = storage.MakePrivateURL(mac, domain, key, deadline)
	} else {
		Url = storage.MakePublicURL(domain, key)
	}
	// 下载Url的内容
	resp, err := http.Get(Url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载对象时 HTTP 状态码为 %d", resp.StatusCode)
	}
	数据, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return 数据, nil
}

// Move 在同一空间内移动对象，允许覆盖目标。成功时返回 true，失败时返回 false 和错误。
func (fc *E七牛KODO储存器) Move(srcKey string, destKey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	srcKey = fc.配置.PathPrefix + srcKey
	destKey = fc.配置.PathPrefix + destKey

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	err := bucketManager.Move(fc.配置.Bucket, srcKey, fc.配置.Bucket, destKey, true)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Copy 在同一空间内复制对象，允许覆盖目标。成功时返回 true，失败时返回 false 和错误。
func (fc *E七牛KODO储存器) Copy(srcKey string, destKey string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	srcKey = fc.配置.PathPrefix + srcKey
	destKey = fc.配置.PathPrefix + destKey

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	err := bucketManager.Copy(fc.配置.Bucket, srcKey, fc.配置.Bucket, destKey, true)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Exists 查询对象元数据。成功返回 true，未找到和其他查询失败均返回 false 及 SDK 错误。
func (fc *E七牛KODO储存器) Exists(key string) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	_, err := bucketManager.Stat(fc.配置.Bucket, key)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Size 查询对象的字节数，查询失败时返回 0 和错误。
func (fc *E七牛KODO储存器) Size(key string) (int64, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	stat, err := bucketManager.Stat(fc.配置.Bucket, key)
	if err != nil {
		return 0, err
	}

	return stat.Fsize, nil
}

// List 按前缀列举最多 1000 个对象，返回移除配置前缀的键名。本次只取第一页。
func (fc *E七牛KODO储存器) List(prefix string) ([]string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	keys := []string{}

	prefix = fc.配置.PathPrefix + prefix

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	entries, _, _, _, err := bucketManager.ListFiles(fc.配置.Bucket, prefix, "", "", 1000)
	if err != nil {
		return keys, err
	}
	for _, entry := range entries {
		entry.Key = strings.TrimPrefix(entry.Key, fc.配置.PathPrefix)

		keys = append(keys, entry.Key)
	}

	return keys, nil

}

// Delete 删除指定对象并返回 SDK 的操作错误。
func (fc *E七牛KODO储存器) Delete(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	err := bucketManager.Delete(fc.配置.Bucket, key)
	if err != nil {
		return err
	}

	return nil
}

// MimeType 查询对象的 MIME 类型。查询失败时返回空串和错误。
func (fc *E七牛KODO储存器) MimeType(key string) (string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	key = fc.配置.PathPrefix + key

	mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
	bucketManager := storage.NewBucketManager(mac, fc.配置.StorageConfig)

	stat, err := bucketManager.Stat(fc.配置.Bucket, key)
	if err != nil {
		return "", err
	}

	return stat.MimeType, nil
}
