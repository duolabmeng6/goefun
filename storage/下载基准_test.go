package storage_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/duolabmeng6/goefun/v2/storage"
	"github.com/duolabmeng6/goefun/v2/storage/oss"
	"github.com/duolabmeng6/goefun/v2/storage/qiniu"
)

// Benchmark门店下载 测量同一份内容从本地 HTTP 服务到调用者的读取，核对完整字节。
func Benchmark门店下载(b *testing.B) {
	for _, mode := range []string{"OSS", "七牛公开", "七牛私有", "七牛分块"} {
		for _, tc := range []struct {
			name string
			n    int
		}{{"小票", 256}, {"清单", 128 << 10}, {"图像", 1 << 20}, {"归档", 4 << 20}} {
			b.Run(mode+"/"+tc.name, func(b *testing.B) {
				data := bytes.Repeat([]byte{0, 255, 'B', 10}, tc.n/4)
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if mode == "七牛分块" {
						w.(http.Flusher).Flush()
					} else {
						w.Header().Set("Content-Length", strconv.Itoa(len(data)))
					}
					w.Write(data)
				}))
				defer server.Close()
				var disk storage.E文件储存接口
				if mode == "OSS" {
					disk = oss.New阿里云OSS储存器(oss.E配置{Endpoint: server.URL, Bucket: "demo-bucket", AccessKeyID: "sample", AccessKeySecret: "local"})
				} else {
					disk = qiniu.New七牛KODO储存器(qiniu.E配置{Domain: server.URL, Bucket: "demo-bucket", AccessKeyID: "sample", AccessKeySecret: "local", Private: mode == "七牛私有"})
				}
				var got []byte
				var err error
				for b.Loop() {
					got, err = disk.Get("2026-12-31/青禾书店 000386.txt")
					if err != nil {
						b.Fatal(err)
					}
				}
				if !bytes.Equal(got, data) {
					b.Fatal("回读不一致")
				}
			})
		}
	}
}
