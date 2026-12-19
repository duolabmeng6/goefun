package ecore

import (
	"bufio"
	"bytes"
	"log"
	"os/exec"
	"time"
)

// E延时 让当前协程暂停指定毫秒数。非正值立即返回。
func E延时(欲等待的时间 int64) {
	time.Sleep(time.Duration(欲等待的时间) * time.Millisecond)
}

// E运行_win 启动 PowerShell，把命令写入其标准输入，按 GBK 解码标准输出。
//
// 启动失败或等待时命令出错会 panic。不等待时可能读不到完整结果。只能执行可信命令。
func E运行_win(欲运行的命令行 string, 是否等待程序运行完毕 bool) string {
	var err error
	//cmd := exec.Command("cmd")
	cmd := exec.Command("powershell")
	// 启动前准备完整输入，避免命令写入与进程读取同一缓冲区发生竞争。
	cmd.Stdin = bytes.NewBufferString(欲运行的命令行)
	var out bytes.Buffer
	cmd.Stdout = &out
	err = cmd.Start()

	if err != nil {
		panic(err)
	}
	if 是否等待程序运行完毕 {
		err = cmd.Wait()
		if err != nil {
			panic(err)
		}
	}

	rt := E文本编码转换(out.String(), "gbk", "utf-8")
	//fmt.Println(rt)

	return rt
}

// E运行_mac 使用 bash 执行可信的命令行，要求系统中能找到 bash。
//
// fc 非 nil 时必须是 func(string)，会在独立协程中逐行接收标准输出。未提供回调时不收集标准输出。
//
// 管道或启动失败会调用 log.Fatal 退出进程。即使等待命令结束，读取回调也可能尚未结束，不宜依赖返回值取得完整输出。
func E运行_mac(欲运行的命令行 string, 是否等待程序运行完毕 bool, fc interface{}) string {
	// 启动一个新的进程运行命令
	cmd := exec.Command("bash", "-c", 欲运行的命令行)

	// 获取命令的输出和错误
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		log.Fatal(err)
	}

	// 实时检查输出,并调用回调函数
	output := ""
	if fc != nil {
		go func() {
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				line := scanner.Text()
				fc.(func(string))(line)
				output += line + "\n"
			}
		}()
	}

	// 运行命令
	err = cmd.Start()
	if err != nil {
		log.Fatal(err)
	}

	// 等待命令完成
	if 是否等待程序运行完毕 {
		err = cmd.Wait()
		if err != nil {
			// 读取并返回错误输出
			scanner := bufio.NewScanner(stderr)
			for scanner.Scan() {
				line := scanner.Text()
				output += line + "\n"
			}
		}
	}

	return output
}
