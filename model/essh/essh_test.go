package ssh_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	ssh "github.com/duolabmeng6/goefun/v2/model/essh"
)

// TestNewESSH 验证本地连接关闭后不能再创建命令会话。
func TestNewESSH(t *testing.T) {
	port, stop := loopbackSSH()
	defer stop()
	c := ssh.NewESSH()
	if err := c.E连接服务器("127.0.0.1", port, "demo", "local"); err != nil {
		t.Fatal(err)
	}
	if err := c.E关闭(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.E执行命令("status"); err == nil {
		t.Error("已关闭的连接不能创建会话")
	}
}

// TestESSH_E连接服务器 缺少有效端口时返回本地地址错误。
func TestESSH_E连接服务器(t *testing.T) {
	c := ssh.NewESSH()
	if err := c.E连接服务器("127.0.0.1", -1, "demo", "local"); err == nil {
		c.E关闭()
		t.Fatal("非法端口应报错")
	}
}

// TestESSH_E执行命令 核对固定响应去除空白后的值与非零退出状态。
func TestESSH_E执行命令(t *testing.T) {
	c, closeClient := localSSH()
	defer closeClient()
	if out, err := c.E执行命令("status"); err != nil || out != "ready" {
		t.Fatalf("输出 %q，错误 %v", out, err)
	}
	if out, err := c.E执行命令("unsupported"); err == nil || out != "" {
		t.Errorf("失败响应 %q，错误 %v", out, err)
	}
}

// TestESSH_E执行命令2 在超时限制内检查回调接收的行顺序。
func TestESSH_E执行命令2(t *testing.T) {
	c, closeClient := localSSH()
	defer closeClient()
	lines := make(chan string, 2)
	err := c.E执行命令2("lines", func(line string) bool {
		lines <- line
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"first", "second"} {
		select {
		case got := <-lines:
			if got != want {
				t.Errorf("回调 %q，期望 %q", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("等待回调超时")
		}
	}
}

// TestESSH_SFTP 检查多块传输的实际文件内容、进度、列表与缺失文件错误。
func TestESSH_SFTP(t *testing.T) {
	c, closeClient := localSSH()
	defer closeClient()
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "target")
	payload := bytes.Repeat([]byte("abcd"), 800)
	if err := os.WriteFile(source, payload, 0600); err != nil {
		t.Fatal(err)
	}
	var progress []int
	record := func(n int) { progress = append(progress, n) }
	verify := func() {
		t.Helper()
		if len(progress) < 2 || progress[len(progress)-1] != 100 || !sort.IntsAreSorted(progress) {
			t.Fatalf("进度 %v", progress)
		}
		progress = nil
	}
	if err := c.E上传文件(source, "/docs/item", record); err != nil {
		t.Fatal(err)
	}
	verify()
	if list, err := c.E取文件列表("/docs"); err != nil || !reflect.DeepEqual(list, []string{"item"}) {
		t.Fatalf("目录内容 %v，错误 %v", list, err)
	}
	if err := c.E下载文件("/docs/item", target, record); err != nil {
		t.Fatal(err)
	}
	verify()
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("下载 %d 字节，错误 %v", len(got), err)
	}
	if err := c.E下载文件("/docs/absent", target, record); err == nil {
		t.Fatal("缺失源文件应报错")
	}
	if err := c.E上传文件(source+".missing", "/docs/absent", record); err == nil {
		t.Fatal("缺失本地文件应报错")
	}
}
