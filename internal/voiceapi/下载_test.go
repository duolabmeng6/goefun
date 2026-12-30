package voiceapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/duolabmeng6/goefun/v2/internal/testcheck"
	"github.com/duolabmeng6/goefun/v2/voice"
)

// TestClient_Download 确保临时地址没有鉴权头和 Cookies，下载错误不泄漏签名。
func TestClient_Download(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Api-Key") != "" {
			t.Error("下载请求带有凭据")
		}
		if r.URL.Path == "/fail" {
			http.Error(w, "secret", http.StatusForbidden)
			return
		}
		testcheck.Checkf(t, r.URL.Query().Get("sig") == "secret", "下载请求丢失签名")
		_, _ = io.WriteString(w, "audio")
	}))
	defer s.Close()
	u, _ := url.Parse(s.URL)
	jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "private"}})
	c, err := New(voice.Config{BaseURL: s.URL, APIKey: "private", HTTPClient: &http.Client{Jar: jar}}, Service{})
	testcheck.NoError(t, err)
	ctx := context.Background()
	b, err := c.Download(ctx, s.URL+"/demo?sig=secret")
	if err != nil || string(b) != "audio" || len(jar.Cookies(u)) != 1 {
		t.Fatal(b, err)
	}
	for _, invalid := range []string{"", "file:///audio.wav", "https://u:secret@example.org", "http://example.org/private", "https://127.0.0.2/audio", "https://[::1]/", "https://localhost/", "https://169.254.169.254/", "https://10.1.2.3/private", s.URL + "/fail?sig=secret"} {
		if _, err = c.Download(ctx, invalid); !errors.Is(err, voice.ErrProvider) || strings.Contains(err.Error(), "secret") {
			t.Error(err)
		}
	}
}

// 显式指定回环服务器，用临时路径下载一段示例字节。
func ExampleClient_Download() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte{1, 0}) }))
	defer s.Close()
	c, err := New(voice.Config{APIKey: "demo", BaseURL: s.URL}, Service{})
	if err != nil {
		panic(err)
	}
	b, err := c.Download(context.Background(), s.URL+"/sample")
	if err != nil {
		panic(err)
	}
	fmt.Println(b)
	// Output: [1 0]
}
