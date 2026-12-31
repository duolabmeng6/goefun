package qiniu

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/storage"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/internal/httpbody"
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
// 下载域名无效时 Get 返回错误，不影响上传。
func New七牛KODO储存器(配置 E配置) *E七牛KODO储存器 {
	if 配置.PathPrefix != "" && !strings.HasSuffix(配置.PathPrefix, "/") {
		配置.PathPrefix += "/"
	}

	domain := 配置.Domain
	base, err := url.Parse(domain)
	if err != nil || base.Hostname() == "" || base.Scheme != "https" && base.Scheme != "http" || strings.ContainsAny(domain, "?#") {
		配置.Domain = ""
	}
	return &E七牛KODO储存器{配置: 配置}
}

// getToken 为指定空间内的完整对象键生成上传凭证，不发出请求。
func (fc *E七牛KODO储存器) getToken(key string) string {
	policy := storage.PutPolicy{Scope: fc.配置.Bucket + ":" + key}
	return policy.UploadToken(auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret))
}

// Put 将数据转为字节并上传到带前缀的对象键，返回七牛 SDK 的上传错误。调用期间持有实例锁。
func (fc *E七牛KODO储存器) Put(key string, data interface{}) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	key = fc.配置.PathPrefix + key
	content := convert.E到字节集(data)
	uploader := storage.NewFormUploaderEx(fc.配置.StorageConfig, nil)
	return uploader.Put(context.Background(), &storage.PutRet{}, fc.getToken(key), key, bytes.NewReader(content), int64(len(content)), &storage.PutExtra{})
}

// Get 读取配置域名下对象的全部内容，私有空间会生成一小时有效的下载地址。
//
// 按原始对象键传入，空格、百分号和问号不必自行编码。域名须包含 HTTP 或 HTTPS 协议，不能附带查询或片段。
// HTTP 状态码不在 200 至 299 之间时返回错误。
func (fc *E七牛KODO储存器) Get(key string) ([]byte, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	key = fc.配置.PathPrefix + key
	domain := fc.配置.Domain
	if domain == "" {
		return nil, fmt.Errorf("七牛下载域名无效")
	}
	var address string
	if fc.配置.Private {
		mac := auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret)
		address = storage.MakePrivateURLv2(mac, domain, key, time.Now().Add(time.Hour).Unix())
	} else {
		address = storage.MakePublicURLv2(domain, key)
	}
	resp, err := http.Get(address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载对象时 HTTP 状态码为 %d", resp.StatusCode)
	}
	data, err := httpbody.ReadAll(resp.Body, resp.ContentLength)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// manager 按当前的服务端点与访问配置创建空间管理器。
func (fc *E七牛KODO储存器) manager() *storage.BucketManager {
	return storage.NewBucketManager(auth.New(fc.配置.AccessKeyID, fc.配置.AccessKeySecret), fc.配置.StorageConfig)
}

// Move 在同一空间内移动对象，允许覆盖目标。源键与目标键相同时返回错误。成功时返回 true，失败时返回 false 和错误。
func (fc *E七牛KODO储存器) Move(srcKey string, destKey string) (bool, error) {
	if srcKey == destKey {
		return false, fs.ErrInvalid
	}
	return fc.transfer(srcKey, destKey, true)
}

// Copy 在同一空间内复制对象，允许覆盖目标。成功时返回 true，失败时返回 false 和错误。
func (fc *E七牛KODO储存器) Copy(srcKey string, destKey string) (bool, error) {
	return fc.transfer(srcKey, destKey, false)
}

// transfer 对来源与目标使用相同的空间、前缀和覆盖选项。
func (fc *E七牛KODO储存器) transfer(src, dst string, move bool) (bool, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	m := fc.manager()
	op := m.Copy
	if move {
		op = m.Move
	}
	bucket, prefix := fc.配置.Bucket, fc.配置.PathPrefix
	err := op(bucket, prefix+src, bucket, prefix+dst, true)
	return err == nil, err
}

// stat 查询对象元数据。失败时返回零值和原始错误。
func (fc *E七牛KODO储存器) stat(key string) (storage.FileInfo, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	info, err := fc.manager().Stat(fc.配置.Bucket, fc.配置.PathPrefix+key)
	if err != nil {
		return storage.FileInfo{}, err
	}
	return info, nil
}

// Exists 查询对象元数据。成功返回 true，未找到和其他查询失败均返回 false 及 SDK 错误。
func (fc *E七牛KODO储存器) Exists(key string) (bool, error) {
	_, err := fc.stat(key)
	return err == nil, err
}

// Size 查询对象的字节数，查询失败时返回 0 和错误。
func (fc *E七牛KODO储存器) Size(key string) (int64, error) {
	info, err := fc.stat(key)
	return info.Fsize, err
}

// List 按前缀列举最多 1000 个对象，返回移除配置前缀的键名。本次只取第一页。
func (fc *E七牛KODO储存器) List(prefix string) ([]string, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	base := fc.配置.PathPrefix
	entries, _, _, _, err := fc.manager().ListFiles(fc.配置.Bucket, base+prefix, "", "", 1000)
	if err != nil {
		return []string{}, err
	}
	keys := make([]string, len(entries))
	for i, entry := range entries {
		keys[i] = strings.TrimPrefix(entry.Key, base)
	}
	return keys, nil
}

// Delete 删除指定对象并返回 SDK 的操作错误。
func (fc *E七牛KODO储存器) Delete(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()
	return fc.manager().Delete(fc.配置.Bucket, fc.配置.PathPrefix+key)
}

// MimeType 查询对象的 MIME 类型。查询失败时返回空串和错误。
func (fc *E七牛KODO储存器) MimeType(key string) (string, error) {
	info, err := fc.stat(key)
	return info.MimeType, err
}
