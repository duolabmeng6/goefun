// Package ssh 提供 SSH 会话和 SFTP 文件传输。导入路径的末段为 essh，包名为 ssh。
//
// 现有实现不验证主机密钥，只能用于可信的隔离环境。示例均使用回环服务和内存文件系统。
package ssh

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	gofile "github.com/duolabmeng6/goefun/v3/file"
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

// NewESSH 创建未连接的 SSH 客户端。先调用 [ESSH.E连接服务器]，连接成功后用 [ESSH.E关闭] 释放资源。
func NewESSH() *ESSH {
	return &ESSH{
		client:     nil,
		sftpClient: nil,
	}
}

// E连接服务器 用指定的主机、端口和登录参数建立 SSH 连接。拨号或协商失败时返回错误。
//
// 当前实现跳过主机密钥校验且未设置显式拨号超时，仅适用于受控环境。重新连接前应先关闭旧连接。
func (e *ESSH) E连接服务器(服务器IP地址 string, 端口 int, 用户名 string, 密码 string) error {
	config := &ssh.ClientConfig{
		User: 用户名,
		Auth: []ssh.AuthMethod{
			ssh.Password(密码),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	var err error
	e.client, err = ssh.Dial("tcp", fmt.Sprintf("%s:%d", 服务器IP地址, 端口), config)
	if err != nil {
		return err
	}
	return err
}

// E执行命令 在已有连接上创建独立会话，成功时返回去掉首尾空白的标准输出与错误输出。会话或执行失败时返回空串和错误。
func (e *ESSH) E执行命令(命令 string) (string, error) {
	session, err := e.client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	output, err := session.CombinedOutput(命令)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// E执行命令2 在已有连接上启动会话，用独立的 goroutine 将标准输出逐行传入非 nil 回调。回调返回 false 时尝试关闭会话。
//
// 返回会话等待结果。最后一次回调可能晚于函数返回，调用方应自行同步并避免并发读写共享数据。
func (e *ESSH) E执行命令2(命令 string, fn func(回调信息 string) bool) error {
	session, err := e.client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	stdoutPipe, err := session.StdoutPipe()
	if err != nil {
		return err
	}

	err = session.Start(命令)
	if err != nil {
		return err
	}

	// 创建协程来处理输出
	go func() {
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			if !fn(scanner.Text()) { // 如果回调函数返回 false，则停止执行
				session.Close() // 尝试关闭会话来停止命令
				return
			}
		}
	}()

	return session.Wait() // 等待命令执行完成或被中断
}

// E关闭 先尝试关闭已建立的 SFTP 会话，再返回 SSH 连接的关闭结果。必须在连接成功后调用。
func (e *ESSH) E关闭() error {
	if e.sftpClient != nil {
		e.sftpClient.Close()
	}
	return e.client.Close()
}

// _sftpConn 在已有 SSH 连接上延迟创建并复用 SFTP 客户端，初始化错误返回给上层。
func (e *ESSH) _sftpConn() error {
	if e.sftpClient == nil {
		var err error
		e.sftpClient, err = sftp.NewClient(e.client)
		if err != nil {
			return err
		}
	}
	return nil
}

// E上传文件 通过 SFTP 将本地文件写到远端目标，已有目标可能被覆盖。父目录缺失时只尝试创建一级。
//
// 非空文件每写完一块就按整数百分比调用 fn，回调不能为 nil。传输中断时目标可能只包含部分内容。
func (e *ESSH) E上传文件(本地文件 string, 远程文件 string, fn func(进度 int)) error {
	err := e._sftpConn()
	if err != nil {
		return err
	}

	localFile, err := os.Open(本地文件)
	if err != nil {
		return err
	}
	defer localFile.Close()

	//检查远程文件夹是否存在
	fdir := gofile.E文件取父目录(远程文件)
	_, err = e.sftpClient.Stat(fdir)
	if err != nil {
		//文件夹不存在
		err = e.sftpClient.Mkdir(fdir)
		if err != nil {
			return err
		}
	}
	remoteFile, err := e.sftpClient.Create(远程文件)
	if err != nil {
		return err
	}
	defer remoteFile.Close()

	stat, err := localFile.Stat()
	if err != nil {
		return err
	}

	buffer := make([]byte, 1024)
	bytesRead := 0
	totalBytesRead := 0
	for {
		n, err := localFile.Read(buffer)
		if n == 0 {
			break
		}
		if err != nil {
			return err
		}
		bytesRead += n
		_, err = remoteFile.Write(buffer[:n])
		if err != nil {
			return err
		}
		totalBytesRead += n
		progress := int(float32(totalBytesRead) / float32(stat.Size()) * 100)
		fn(progress)
	}
	return nil
}

// E下载文件 通过 SFTP 下载远端文件到本地路径，创建或截断目标文件。父目录须已存在。
//
// fn 必须非 nil，进度以整数百分比表示。传输结束后还会调用一次 fn(100)，可能重复报告完成。
func (e *ESSH) E下载文件(远程文件 string, 本地文件 string, fn func(进度 int)) error {
	err := e._sftpConn()
	if err != nil {
		return err
	}
	sftp, err := sftp.NewClient(e.client)
	if err != nil {
		return err
	}
	defer sftp.Close()

	remoteFile, err := sftp.Open(远程文件)
	if err != nil {
		return err
	}
	defer remoteFile.Close()

	stat, err := remoteFile.Stat()
	if err != nil {
		return err
	}

	localFile, err := os.Create(本地文件)
	if err != nil {
		return err
	}
	defer localFile.Close()

	buffer := make([]byte, 1024)
	totalBytesRead := 0
	for {
		n, err := remoteFile.Read(buffer)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 {
			break
		}

		_, err = localFile.Write(buffer[:n])
		if err != nil {
			return err
		}
		totalBytesRead += n
		progress := int(float64(totalBytesRead) / float64(stat.Size()) * 100)
		fn(progress)
	}

	// 确保在文件传输完成时报告100%
	fn(100)

	return nil
}

// E取文件列表 通过 SFTP 读取远端目录的直接子项名称，包含文件和目录，不含父路径。连接或读取失败时返回错误。
func (e *ESSH) E取文件列表(远程文件夹 string) ([]string, error) {
	err := e._sftpConn()
	if err != nil {
		return nil, err
	}
	files, err := e.sftpClient.ReadDir(远程文件夹)
	if err != nil {
		return nil, err
	}

	var fileList []string
	for _, file := range files {
		fileList = append(fileList, file.Name())
	}
	return fileList, nil
}
