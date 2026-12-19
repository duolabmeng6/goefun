package storage

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qiniu/go-sdk/v7/client"
	"github.com/qiniu/go-sdk/v7/storage"
)

// localObjects 保存一个测试会话的对象，所有读写都限定在内存中。
type localObjects struct {
	mu    sync.Mutex
	files map[string][]byte
}

// keys 只列出符合前缀的键。调用前应持有互斥锁。
func (s *localObjects) keys(prefix string) []string {
	var keys []string
	for key := range s.files {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// oss 接受本地 OSS 客户端的读写、元数据、列举及复制请求。
func (s *localObjects) oss(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("Authorization") == "" {
		http.Error(w, "missing signature", 403)
		return
	}
	key := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/demo-bucket"), "/")
	if r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2" {
		w.Header().Set("Content-Type", "application/xml")
		io.WriteString(w, "<ListBucketResult>")
		for _, name := range s.keys(r.URL.Query().Get("prefix")) {
			fmt.Fprintf(w, "<Contents><Key>%s</Key></Contents>", url.QueryEscape(name))
		}
		io.WriteString(w, "</ListBucketResult>")
		return
	}
	if !strings.HasPrefix(key, "docs/") {
		http.Error(w, "missing prefix", 400)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if from := r.Header.Get("X-Oss-Copy-Source"); from != "" {
			source, err := url.PathUnescape(from)
			if err != nil {
				http.Error(w, "bad path", 400)
				return
			}
			data, ok := s.files[strings.TrimPrefix(source, "/demo-bucket/")]
			if !ok {
				http.Error(w, "not found", 404)
				return
			}
			s.files[key] = data
			w.Header().Set("Content-Type", "application/xml")
			io.WriteString(w, "<CopyObjectResult><ETag>local</ETag></CopyObjectResult>")
			return
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read failed", 400)
			return
		}
		s.files[key] = data
		w.WriteHeader(200)
	case http.MethodGet, http.MethodHead:
		data, ok := s.files[key]
		if !ok {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.Header().Set("Content-Type", http.DetectContentType(data))
		if r.Method == http.MethodGet {
			w.Write(data)
		}
	case http.MethodDelete:
		delete(s.files, key)
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}

// objectKey 从资源管理请求的路径段取得当前测试桶中的键。
func objectKey(part string) string {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(part, "="))
	if err != nil || !strings.HasPrefix(string(b), "demo-bucket:docs/") {
		return ""
	}
	return strings.TrimPrefix(string(b), "demo-bucket:")
}

// kodo 处理本地七牛 SDK 发出的表单上传、资源管理和下载请求。
func (s *localObjects) kodo(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	p := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.Split(p, "/")
	switch parts[0] {
	case "":
		if err := r.ParseMultipartForm(1024 * 1024); err != nil {
			http.Error(w, "invalid form", 400)
			return
		}
		defer r.MultipartForm.RemoveAll()
		key := r.FormValue("key")
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "no file", 400)
			return
		}
		defer file.Close()
		if !strings.HasPrefix(key, "docs/") || r.FormValue("token") == "" {
			http.Error(w, "invalid form", 400)
			return
		}
		data, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "read failed", 400)
			return
		}
		s.files[key] = data
		json.NewEncoder(w).Encode(map[string]string{"key": key, "hash": "local"})
	case "docs":
		if data, ok := s.files[p]; ok {
			w.Write(data)
		} else {
			w.WriteHeader(404)
		}
	case "list":
		var keys []map[string]string
		for _, key := range s.keys(r.URL.Query().Get("prefix")) {
			keys = append(keys, map[string]string{"key": key})
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"items": keys})
	case "stat", "copy", "move", "delete":
		if len(parts) < 2 {
			http.Error(w, "invalid path", 400)
			return
		}
		key := objectKey(parts[1])
		data, ok := s.files[key]
		if !ok {
			w.WriteHeader(612)
			io.WriteString(w, "{\"error\":\"not found\"}")
			return
		}
		if parts[0] == "stat" {
			json.NewEncoder(w).Encode(map[string]interface{}{"fsize": len(data), "mimeType": http.DetectContentType(data)})
			return
		}
		if parts[0] != "delete" {
			if len(parts) < 3 || objectKey(parts[2]) == "" {
				http.Error(w, "no destination", 400)
				return
			}
			s.files[objectKey(parts[2])] = data
		}
		if parts[0] != "copy" {
			delete(s.files, key)
		}
		io.WriteString(w, "{}")
	default:
		w.WriteHeader(404)
	}
}

// newLocalOSS 指定回环地址和测试用占位凭据，禁止使用实际桶。
func newLocalOSS() (*阿里云OSS储存器, func()) {
	objects := &localObjects{files: make(map[string][]byte)}
	server := httptest.NewServer(http.HandlerFunc(objects.oss))
	disk := New阿里云OSS储存器(阿里云OSS储存器配置{
		Bucket: "demo-bucket", PathPrefix: "docs", Endpoint: server.URL,
		AccessKeyID: "sample", AccessKeySecret: "local-example",
	})
	return disk, server.Close
}

// localTransport 只允许 SDK 与本次测试的回环地址通信。
type localTransport struct {
	host      string
	transport http.RoundTripper
}

// RoundTrip 在发送请求前检查主机及端口。
func (tr localTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != tr.host {
		return nil, errors.New("拒绝非测试地址")
	}
	return tr.transport.RoundTrip(r)
}

// newLocalKODO 把上传、下载和资源管理端点都指到同一个回环服务。
// 此辅助函数修改 SDK 的默认客户端，只供串行测试和示例使用。
func newLocalKODO() (*七牛KODO储存器, func()) {
	objects := &localObjects{files: make(map[string][]byte)}
	server := httptest.NewServer(http.HandlerFunc(objects.kodo))
	host := strings.TrimPrefix(server.URL, "http://")
	region := &storage.Region{SrcUpHosts: []string{host}, CdnUpHosts: []string{host}, RsHost: host, RsfHost: host, ApiHost: host, IovipHost: host, IoSrcHost: host}
	cfg := &storage.Config{Region: region, CentralRsHost: host, RsHost: host, RsfHost: host, UpHost: host, ApiHost: host, IoHost: host}
	previous := client.DefaultClient
	client.DefaultClient = client.Client{Client: &http.Client{Transport: localTransport{host, server.Client().Transport}, Timeout: 3 * time.Second}}
	disk := New七牛KODO储存器(七牛KODO储存器配置{
		Bucket: "demo-bucket", PathPrefix: "docs", domain: server.URL, StorageConfig: cfg,
		AccessKeyID: "sample", AccessKeySecret: "local-example",
	})
	return disk, func() { client.DefaultClient = previous; server.Close() }
}
