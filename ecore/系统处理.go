package ecore

import (
    "bufio"
    "bytes"
    "log"
    "os/exec"
    "time"
)

// E延时 暂停程序执行指定的毫秒数
//
// 参数：
//   欲等待的时间 int64 - 要等待的毫秒数
func E延时(欲等待的时间 int64) {
    time.Sleep(time.Duration(欲等待的时间) * time.Millisecond)
}

// E运行_win 在Windows系统上运行命令行
//
// 参数：
//   欲运行的命令行 string - 要执行的命令
//   是否等待程序运行完毕 bool - 是否等待命令执行完成
//
// 返回值：
//   string - 命令执行的输出结果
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

// E运行_mac 在Mac/Linux系统上运行命令行
//
// 参数：
//   欲运行的命令行 string - 要执行的命令
//   是否等待程序运行完毕 bool - 是否等待命令执行完成
//   fc interface{} - 回调函数，用于实时获取输出
//
// 返回值：
//   string - 命令执行的输出结果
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
