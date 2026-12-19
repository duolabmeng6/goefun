package process

import (
	"bufio"
	"bytes"
	"io"
	"os/exec"
	"strings"
	"time"
)

// E延时 让当前协程暂停指定毫秒数。非正值立即返回。
func E延时(欲等待的时间 int64) {
	time.Sleep(time.Duration(欲等待的时间) * time.Millisecond)
}

// E运行_win 启动 PowerShell，将可信命令写入标准输入。等待时返回标准输出的原始字节串。
//
// 启动失败或同步执行失败会 panic。传 false 时立即返回空串，由后台回收子进程。
// 若终端输出 GBK，请在调用处通过 encoding 包转为 UTF-8。
func E运行_win(欲运行的命令行 string, 是否等待程序运行完毕 bool) string {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "-")
	cmd.Stdin = strings.NewReader(欲运行的命令行)
	if !是否等待程序运行完毕 {
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		go cmd.Wait()
		return ""
	}
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	return string(out)
}

// E运行_mac 使用 bash 执行可信命令。提供 func(string) 回调时逐行传递标准输出，去掉换行符。
// 等待时在所有回调结束后返回收集的文本，每行末尾补一个换行符。未提供回调时丢弃标准输出。
// 启动失败返回空串，非零退出时附加标准错误。不等待时立即返回空串，回调在后台运行。
func E运行_mac(欲运行的命令行 string, 是否等待程序运行完毕 bool, fc any) string {
	cmd := exec.Command("bash", "-c", 欲运行的命令行)
	callback, _ := fc.(func(string))
	var stderr bytes.Buffer
	if 是否等待程序运行完毕 {
		cmd.Stderr = &stderr
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return ""
	}
	if err := cmd.Start(); err != nil {
		return ""
	}
	collect := func() string {
		var text strings.Builder
		if callback == nil {
			io.Copy(io.Discard, out)
		} else {
			reader := bufio.NewReader(out)
			for {
				line, err := reader.ReadString('\n')
				if len(line) > 0 {
					line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
					callback(line)
					if 是否等待程序运行完毕 {
						text.WriteString(line)
						text.WriteByte('\n')
					}
				}
				if err != nil {
					break
				}
			}
		}
		if err := cmd.Wait(); err != nil {
			text.Write(stderr.Bytes())
		}
		return text.String()
	}
	if 是否等待程序运行完毕 {
		return collect()
	}
	go collect()
	return ""
}
