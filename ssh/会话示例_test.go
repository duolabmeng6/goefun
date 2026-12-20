package ssh_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pkg/sftp"
	protocol "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	ssh "github.com/duolabmeng6/goefun/v2/ssh"
)

// serveSession 只响应固定的演示文本以及内存 SFTP 请求，不启动系统进程。
func serveSession(ch protocol.Channel, requests <-chan *protocol.Request, fs sftp.Handlers) {
	defer ch.Close()
	for request := range requests {
		var data struct{ Value string }
		if err := protocol.Unmarshal(request.Payload, &data); err != nil {
			request.Reply(false, nil)
			continue
		}
		switch request.Type {
		case "subsystem":
			if data.Value != "sftp" {
				request.Reply(false, nil)
				return
			}
			request.Reply(true, nil)
			server := sftp.NewRequestServer(ch, fs)
			defer server.Close()
			server.Serve()
			return
		case "exec":
			request.Reply(true, nil)
			var code uint32
			switch data.Value {
			case "status":
				io.WriteString(ch, "  ready \n")
			case "wide":
				io.WriteString(ch, strings.Repeat("雪", 30000)+"\r\n\n末行")
			case "lines":
				io.WriteString(ch, "first\nsecond\n")
			default:
				code = 1
			}
			ch.SendRequest("exit-status", false, protocol.Marshal(struct{ Code uint32 }{code}))
			return
		default:
			request.Reply(false, nil)
		}
	}
}

// loopbackSSH 只接受一次回环连接，使用临时主机密钥、固定演示账号和独立内存文件系统。
func loopbackSSH(hostKey ...*protocol.PublicKey) (int, func()) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	signer, err := protocol.NewSignerFromKey(key)
	if err != nil {
		panic(err)
	}
	config := &protocol.ServerConfig{PasswordCallback: func(meta protocol.ConnMetadata, pw []byte) (*protocol.Permissions, error) {
		if meta.User() != "demo" || string(pw) != "local" {
			return nil, errors.New("仅接受演示账号")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	if len(hostKey) > 0 {
		*hostKey[0] = signer.PublicKey()
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	accepted := make(chan net.Conn, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, err := ln.Accept()
		accepted <- c
		if err != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(15 * time.Second))
		host, channels, reqs, err := protocol.NewServerConn(c, config)
		if err != nil {
			return
		}
		defer host.Close()
		go protocol.DiscardRequests(reqs)
		fs := sftp.InMemHandler()
		var sessions sync.WaitGroup
		for next := range channels {
			if next.ChannelType() != "session" {
				next.Reject(protocol.UnknownChannelType, "session only")
				continue
			}
			ch, requests, err := next.Accept()
			if err != nil {
				continue
			}
			sessions.Add(1)
			go func() { defer sessions.Done(); serveSession(ch, requests, fs) }()
		}
		sessions.Wait()
	}()
	return ln.Addr().(*net.TCPAddr).Port, func() {
		ln.Close()
		if c := <-accepted; c != nil {
			c.Close()
		}
		<-done
	}
}

// knownFile 直接从测试服务器取得可信密钥，在临时目录写入一条 OpenSSH 主机记录。
func knownFile(dir string, port int, key protocol.PublicKey) string {
	name := filepath.Join(dir, "known_hosts")
	line := knownhosts.Line([]string{fmt.Sprintf("127.0.0.1:%d", port)}, key)
	if err := os.WriteFile(name, []byte(line+"\n"), 0600); err != nil {
		panic(err)
	}
	return name
}

// localSSH 建立本地演示连接并返回成对的清理函数。
func localSSH() (*ssh.ESSH, func()) {
	port, stop := loopbackSSH()
	c := ssh.NewESSH()
	if err := c.E连接服务器("127.0.0.1", port, "demo", "local"); err != nil {
		stop()
		panic(err)
	}
	return c, func() { c.E关闭(); stop() }
}

// 客户端创建后尚未建立连接。
func ExampleNewESSH() {
	c := ssh.NewESSH()
	fmt.Printf("%T\n", c)
	// Output:
	// *ssh.ESSH
}

// 通过受信任的主机记录校验连接。实际部署时使用由管理员核实过的 known_hosts 文件。
func ExampleESSH_E连接已知主机() {
	dir, err := os.MkdirTemp("", "hosts-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	var key protocol.PublicKey
	port, stop := loopbackSSH(&key)
	defer stop()
	name := knownFile(dir, port, key)
	c := ssh.NewESSH()
	if err := c.E连接已知主机("127.0.0.1", port, "demo", "local", name); err != nil {
		panic(err)
	}
	defer c.E关闭()
	fmt.Println("主机匹配")
	// Output:
	// 主机匹配
}

// 仅连接示例的本地回环服务。
func ExampleESSH_E连接服务器() {
	port, stop := loopbackSSH()
	defer stop()
	c := ssh.NewESSH()
	if err := c.E连接服务器("127.0.0.1", port, "demo", "local"); err != nil {
		panic(err)
	}
	defer c.E关闭()
	fmt.Println("已连接")
	// Output:
	// 已连接
}

// 在本地连接成功后检查关闭结果。
func ExampleESSH_E关闭() {
	port, stop := loopbackSSH()
	defer stop()
	c := ssh.NewESSH()
	if err := c.E连接服务器("127.0.0.1", port, "demo", "local"); err != nil {
		panic(err)
	}
	fmt.Println(c.E关闭() == nil)
	// Output:
	// true
}

// 向回环服务请求固定的状态文本。
func ExampleESSH_E执行命令() {
	c, closeClient := localSSH()
	defer closeClient()
	value, err := c.E执行命令("status")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output:
	// ready
}

// 按顺序读取回环服务返回的两行文本。
func ExampleESSH_E执行命令2() {
	c, closeClient := localSSH()
	defer closeClient()
	lines := make(chan string, 2)
	err := c.E执行命令2("lines", func(line string) bool {
		lines <- line
		return true
	})
	if err != nil {
		panic(err)
	}
	for i := 0; i < 2; i++ {
		select {
		case line := <-lines:
			fmt.Println(line)
		case <-time.After(3 * time.Second):
			panic("等待行超时")
		}
	}
	// Output:
	// first
	// second
}

// 向本地服务的内存目录上传并检查最终进度。
func ExampleESSH_E上传文件() {
	c, closeClient := localSSH()
	defer closeClient()
	dir, err := os.MkdirTemp("", "sftp-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(source, []byte("测试"), 0600); err != nil {
		panic(err)
	}
	progress := 0
	if err := c.E上传文件(source, "/docs/note.txt", func(percent int) { progress = percent }); err != nil {
		panic(err)
	}
	fmt.Println(progress)
	// Output:
	// 100
}

// 将内存中的文件下载到另一个临时路径并读取。
func ExampleESSH_E下载文件() {
	c, closeClient := localSSH()
	defer closeClient()
	dir, err := os.MkdirTemp("", "sftp-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(source, []byte("测试"), 0600); err != nil {
		panic(err)
	}
	if err := c.E上传文件(source, "/docs/note.txt", func(int) {}); err != nil {
		panic(err)
	}
	target := filepath.Join(dir, "copy.txt")
	if err := c.E下载文件("/docs/note.txt", target, func(int) {}); err != nil {
		panic(err)
	}
	content, err := os.ReadFile(target)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(content))
	// Output:
	// 测试
}

// 查看本地服务内存目录中的文件名。
func ExampleESSH_E取文件列表() {
	c, closeClient := localSSH()
	defer closeClient()
	dir, err := os.MkdirTemp("", "sftp-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(source, []byte("测试"), 0600); err != nil {
		panic(err)
	}
	if err := c.E上传文件(source, "/docs/note.txt", func(int) {}); err != nil {
		panic(err)
	}
	names, err := c.E取文件列表("/docs")
	if err != nil {
		panic(err)
	}
	fmt.Println(names)
	// Output:
	// [note.txt]
}
