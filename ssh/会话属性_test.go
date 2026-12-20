package ssh_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	protocol "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/duolabmeng6/goefun/v2/ssh"
)

// Test传输进度属性 对照真实临时文件和回环内存服务，核对边界长度、覆盖、百分比单调性与完成通知。
func Test传输进度属性(t *testing.T) {
	c, closeClient := localSSH()
	defer closeClient()
	dir := t.TempDir()
	source, target := filepath.Join(dir, "source"), filepath.Join(dir, "target")
	for _, size := range []int{1, 0, 1023, 1024, 1025, 4097, 32768, 65537, (128 << 10) - 1, 128 << 10, (128 << 10) + 1} {
		data := bytes.Repeat([]byte{byte(size), 0, 255, 42}, size/4+1)[:size]
		if err := os.WriteFile(source, data, 0600); err != nil {
			t.Fatal(err)
		}
		for _, upload := range []bool{true, false} {
			var progress []int
			report := func(n int) { progress = append(progress, n) }
			var err error
			if upload {
				err = c.E上传文件(source, "/docs/item", report)
			} else {
				err = c.E下载文件("/docs/item", target, report)
			}
			if err != nil {
				t.Fatal(err)
			}
			if upload && size == 0 {
				if len(progress) != 0 {
					t.Fatalf("空文件上传不应有进度 %v", progress)
				}
				continue
			}
			n := len(progress)
			if n == 0 || !sort.IntsAreSorted(progress) || progress[0] < 0 || progress[n-1] != 100 || n > 1 && progress[n-2] == 100 {
				t.Fatalf("长度 %d 上传 %t，进度 %v", size, upload, progress)
			}
		}
		if got, err := os.ReadFile(target); err != nil || !bytes.Equal(data, got) {
			t.Fatalf("长度 %d 下载内容不一致 %v", size, err)
		}
	}
}

// Test长行回调属性 验证空行、超过 64 KiB 的内容、无换行末行和回调中止，不启动远端进程。
func Test长行回调属性(t *testing.T) {
	c, closeClient := localSSH()
	defer closeClient()
	for n := 1; n <= 3; n++ {
		lines := make(chan string, 4)
		err := c.E执行命令2("wide", func(s string) bool { lines <- s; return len(lines) < n })
		if n == 3 && err != nil {
			t.Fatal(err)
		}
		if len(lines) != n {
			t.Fatalf("函数返回前完成 %d 行，期望 %d 行", len(lines), n)
		}
		for i, want := range []string{strings.Repeat("雪", 30000), "", "末行"}[:n] {
			if got := <-lines; got != want {
				t.Fatalf("第 %d 行共 %d 字节，期望 %d", i, len(got), len(want))
			}
		}
	}
}

// Test会话重用属性 同一客户端关闭再连接时，应重新创建 SFTP 会话，不能看见旧内存目录。
func Test会话重用属性(t *testing.T) {
	c := ssh.NewESSH()
	if err := c.E关闭(); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		func() {
			port, stop := loopbackSSH()
			defer stop()
			if err := c.E连接服务器("127.0.0.1", port, "demo", "local"); err != nil {
				t.Fatal(err)
			}
			path := fmt.Sprintf("entry%d", i)
			if err := c.E上传文件(name, "/docs/"+path, nil); err != nil {
				t.Fatal(err)
			}
			if list, err := c.E取文件列表("/docs"); err != nil || !reflect.DeepEqual(list, []string{path}) {
				t.Fatalf("会话 %d 目录 %v，错误 %v", i, list, err)
			}
			if err := c.E关闭(); err != nil {
				t.Fatal(err)
			}
			if _, err := c.E取文件列表("/docs"); err == nil {
				t.Fatal("关闭后仍能读取")
			}
			if err := c.E关闭(); err != nil {
				t.Fatal(err)
			}
		}()
	}
}

// TestESSH_E连接已知主机 只有记录、端口与服务器密钥一致才可连接，失败后同一对象仍可连接。
func TestESSH_E连接已知主机(t *testing.T) {
	dir := t.TempDir()
	c := ssh.NewESSH()
	defer c.E关闭()
	var previous protocol.PublicKey
	for _, scene := range []string{"缺记录文件", "端口不符", "密钥不符", "匹配"} {
		t.Run(scene, func(t *testing.T) {
			var key protocol.PublicKey
			port, stop := loopbackSSH(&key)
			defer stop()
			name := filepath.Join(dir, "missing")
			switch scene {
			case "端口不符":
				name = knownFile(dir, 1, key)
			case "密钥不符":
				name = knownFile(dir, port, previous)
			case "匹配":
				name = knownFile(dir, port, key)
			}
			previous = key
			err := c.E连接已知主机("127.0.0.1", port, "demo", "local", name)
			if scene == "匹配" {
				if err != nil {
					t.Fatal(err)
				}
				defer c.E关闭()
				if err := c.E连接已知主机("127.0.0.1", port, "demo", "local", name); err == nil {
					t.Fatal("覆盖已有连接")
				}
				if got, err := c.E执行命令("status"); err != nil || got != "ready" {
					t.Fatalf("原连接 %q %v", got, err)
				}
				return
			}
			if err == nil {
				t.Fatal("未验证主机")
			}
			if scene != "缺记录文件" {
				var reason *knownhosts.KeyError
				if !errors.As(err, &reason) || (len(reason.Want) > 0) != (scene == "密钥不符") {
					t.Fatalf("错误原因 %v", err)
				}
			}
			if _, err := c.E执行命令("status"); err == nil {
				t.Fatal("失败后保留了连接")
			}
		})
	}
}
