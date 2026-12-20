// Package ssh 提供 SSH 会话和 SFTP 文件传输。
//
// 使用 [ESSH.E连接已知主机] 校验主机前，请将 golang.org/x/crypto 升级到 v0.52.0 或更高版本，修复 GO-2026-5015 和 GO-2026-5021。
package ssh

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/bits"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// ESSHI 定义 SSH 会话和 SFTP 传输的调用约定。
type ESSHI interface {

	// E连接服务器 按主机、端口及账号建立连接。
	E连接服务器(服务器IP地址 string, 端口 int, 用户名 string, 密码 string) error

	// E执行命令 返回去掉首尾空白的合并输出或错误。
	E执行命令(命令 string) (string, error)

	// E执行命令2 将标准输出逐行传给回调。返回 false 表示请求停止。
	E执行命令2(命令 string, fn func(回调信息 string) bool) error

	// E关闭 在成功连接后释放会话和连接。
	E关闭() error

	// E上传文件 写入远端文件，回调报告百分比。
	E上传文件(本地文件 string, 远程文件 string, fn func(进度 int)) error

	// E下载文件 保存本地文件，回调报告百分比。
	E下载文件(远程文件 string, 本地文件 string, fn func(进度 int)) error

	// E取文件列表 返回远端目录的直接子项名称。
	E取文件列表(远程文件夹 string) ([]string, error)
}

// ESSH 保存 SSH 连接和按需初始化的 SFTP 会话。不要并发初始化或关闭。
type ESSH struct {
	ESSHI
	client     *ssh.Client
	sftpClient *sftp.Client
}

// NewESSH 创建未连接的客户端。优先使用 [ESSH.E连接已知主机]，连接后用 [ESSH.E关闭] 释放资源。
func NewESSH() *ESSH { return &ESSH{} }

// E连接已知主机 用指定的 OpenSSH known_hosts 文件校验主机身份，未知或不匹配时拒绝连接。
//
// 主机记录应来自可信渠道。建立 TCP 连接与 SSH 握手共用 15 秒期限，成功后不限制传输时长。
func (e *ESSH) E连接已知主机(服务器IP地址 string, 端口 int, 用户名, 密码, 主机记录文件 string) error {
	verify, err := knownhosts.New(主机记录文件)
	if err != nil {
		return err
	}
	return e.connect(服务器IP地址, 端口, 用户名, 密码, verify)
}

// E连接服务器 按原调用方式建立连接，跳过主机密钥校验，仅限可信的隔离环境。
//
// Deprecated: 请使用 [ESSH.E连接已知主机] 验证主机身份。
func (e *ESSH) E连接服务器(服务器IP地址 string, 端口 int, 用户名 string, 密码 string) error {
	return e.connect(服务器IP地址, 端口, 用户名, 密码, ssh.InsecureIgnoreHostKey())
}

// connect 只在拨号成功后保存连接，避免重复连接时覆盖尚未释放的客户端。
func (e *ESSH) connect(host string, port int, user, password string, verify ssh.HostKeyCallback) error {
	if e.client != nil {
		return errors.New("请先关闭已有连接")
	}
	address := net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
	deadline := time.Now().Add(15 * time.Second)
	conn, err := (&net.Dialer{Deadline: deadline}).Dial("tcp", address)
	if err != nil {
		return err
	}
	if err = conn.SetDeadline(deadline); err != nil {
		conn.Close()
		return err
	}
	session, chans, requests, err := ssh.NewClientConn(conn, address, &ssh.ClientConfig{
		User: user, Auth: []ssh.AuthMethod{ssh.Password(password)}, HostKeyCallback: verify,
	})
	if err != nil {
		return err
	}
	if err = conn.SetDeadline(time.Time{}); err != nil {
		session.Close()
		return err
	}
	e.client = ssh.NewClient(session, chans, requests)
	return nil
}

// session 为单次操作建立独立会话。连接前或关闭后调用均返回错误。
func (e *ESSH) session() (*ssh.Session, error) {
	if e.client == nil {
		return nil, net.ErrClosed
	}
	return e.client.NewSession()
}

// E执行命令 创建独立会话，成功时返回去掉首尾空白的合并输出。会话或执行失败时返回空串和错误。
func (e *ESSH) E执行命令(命令 string) (string, error) {
	session, err := e.session()
	if err != nil {
		return "", err
	}
	defer session.Close()
	data, err := session.CombinedOutput(命令)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// E执行命令2 依次将标准输出的每行交给回调，返回前完成所有回调。回调不能等待本函数返回。
// 回调返回 false 时尝试关闭会话，并返回会话等待结果。换行符不包含在回调参数中。
func (e *ESSH) E执行命令2(命令 string, fn func(回调信息 string) bool) error {
	if fn == nil {
		return errors.New("缺少输出回调")
	}
	session, err := e.session()
	if err != nil {
		return err
	}
	defer session.Close()
	output, err := session.StdoutPipe()
	if err != nil {
		return err
	}
	if err = session.Start(命令); err != nil {
		return err
	}
	reader := bufio.NewReader(output)
	for {
		line, err := reader.ReadString('\n')
		if line != "" && !fn(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")) {
			session.Close()
			break
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return session.Wait()
}

// E关闭 释放 SFTP 和 SSH 连接。重复关闭返回 nil，实例可重新连接。
func (e *ESSH) E关闭() error {
	if e.sftpClient != nil {
		e.sftpClient.Close()
		e.sftpClient = nil
	}
	if e.client == nil {
		return nil
	}
	client := e.client
	e.client = nil
	return client.Close()
}

// sftpConn 在已建立的 SSH 连接上创建并复用 SFTP 客户端。
func (e *ESSH) sftpConn() error {
	if e.client == nil {
		return net.ErrClosed
	}
	if e.sftpClient != nil {
		return nil
	}
	var err error
	e.sftpClient, err = sftp.NewClient(e.client)
	return err
}

// E上传文件 按本地文件的内容覆盖远端普通文件。父目录缺失时尝试创建一级。
// 非空文件按块报告整数百分比，成功关闭后报告一次 100。fn 可以为 nil，中途出错可能留下部分内容。
func (e *ESSH) E上传文件(本地文件 string, 远程文件 string, fn func(进度 int)) error {
	return e.copyFile(本地文件, 远程文件, true, fn)
}

// E下载文件 将远端普通文件下载到本地文件。父目录须已存在，失败可能留下部分内容。
// 成功关闭目标后仅报告一次 100，包括空文件。无需进度时 fn 可为 nil。
func (e *ESSH) E下载文件(远程文件 string, 本地文件 string, fn func(进度 int)) error {
	return e.copyFile(远程文件, 本地文件, false, fn)
}

// copyFile 在截断目标前先确认源文件可读且为普通文件。上传和下载共用校验与进度处理。
func (e *ESSH) copyFile(from, to string, upload bool, fn func(int)) error {
	if err := e.sftpConn(); err != nil {
		return err
	}
	var src fs.File
	var err error
	if upload {
		src, err = os.Open(from)
	} else {
		src, err = e.sftpClient.Open(from)
	}
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() < 0 {
		return errors.New("传输需要长度已知的普通文件")
	}
	var dst io.WriteCloser
	if upload {
		dir := path.Dir(to)
		if _, err := e.sftpClient.Stat(dir); os.IsNotExist(err) {
			if err := e.sftpClient.Mkdir(dir); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		dst, err = e.sftpClient.Create(to)
		if info.Size() == 0 {
			fn = nil
		}
	} else {
		dst, err = os.Create(to)
	}
	if err != nil {
		return err
	}
	return transfer(dst, src, info.Size(), fn)
}

// progress 将已传输字节换算成向下取整的百分比。前提为 0 ≤ copied < size，双字长乘法避免溢出。
func progress(copied, size int64) int {
	hi, lo := bits.Mul64(uint64(copied), 100)
	q, _ := bits.Div64(hi, lo, uint64(size))
	return int(q)
}

// transfer 先写出本轮读到的有效数据，再检查结束或错误。只有字节数一致且关闭成功才报告完成。
func transfer(dst io.WriteCloser, src io.Reader, size int64, fn func(int)) (err error) {
	block := 1024
	if size >= 128<<10 {
		block = 32 << 10
	}
	buf := make([]byte, block)
	var copied int64
	complete := false
	defer func() {
		if closeErr := dst.Close(); err == nil {
			err = closeErr
		}
		if complete && err == nil && fn != nil {
			fn(100)
		}
	}()
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if int64(n) > size-copied {
				return errors.New("源文件长度增加")
			}
			wrote, writeErr := dst.Write(buf[:n])
			if writeErr != nil {
				return writeErr
			}
			if wrote != n {
				return io.ErrShortWrite
			}
			copied += int64(n)
			if fn != nil && copied < size {
				fn(progress(copied, size))
			}
		}
		if readErr == io.EOF {
			if copied != size {
				return fmt.Errorf("预期传输 %d 字节，实际 %d 字节", size, copied)
			}
			complete = true
			return nil
		}
		if readErr != nil {
			return readErr
		}
		if n == 0 {
			return io.ErrNoProgress
		}
	}
}

// E取文件列表 返回远端目录的直接子项名称，失败时返回错误。
func (e *ESSH) E取文件列表(远程文件夹 string) ([]string, error) {
	if err := e.sftpConn(); err != nil {
		return nil, err
	}
	files, err := e.sftpClient.ReadDir(远程文件夹)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	return names, nil
}
