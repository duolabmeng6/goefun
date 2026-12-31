package oss

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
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
		http.Error(w, "missing signature", http.StatusForbidden)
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
			// OSS SDK 用 QueryEscape 构造复制源，空格编码为加号，字面加号编码为 %2B。
			source, err := url.QueryUnescape(from)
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

// newLocalOSS 指定回环地址和测试用占位凭据，禁止使用实际桶。
func newLocalOSS() (*E阿里云OSS储存器, func()) {
	objects := &localObjects{files: make(map[string][]byte)}
	server := httptest.NewServer(http.HandlerFunc(objects.oss))
	disk := New阿里云OSS储存器(E配置{
		Bucket: "demo-bucket", PathPrefix: "docs", Endpoint: server.URL,
		AccessKeyID: "sample", AccessKeySecret: "local-example",
	})
	return disk, server.Close
}
