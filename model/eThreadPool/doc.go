// Package eThreadPool 限制同时执行的任务数，并提供读写锁。
//
// 用 [New线程池] 创建计数器，在启动协程前调用 [E线程池.E加入任务]。
// 每个协程退出时调用 [E线程池.E完成]，登记完全部任务后再调用 [E线程池.E等待任务完成]。
package eThreadPool
