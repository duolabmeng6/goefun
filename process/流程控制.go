package process

import "os"

// E结束 立即以状态码 0 退出当前进程。
//
// 调用后不会执行尚未运行的 defer，也不会等待其他协程。需清理资源时应先完成清理。
func E结束() {
	// 结果当前程序退出
	os.Exit(0)
}
