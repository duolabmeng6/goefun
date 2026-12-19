// Copyright 2023 The duolabmeng6 Authors. All rights reserved.
// license that can be found in the LICENSE file.

// Package ecore 提供中文文本处理、数值转换、日期时间和本地文件操作。
//
// # 文本和数组
//
// [E寻找文本] 从 1 起算，命中后减 1 才是 [E取文本中间] 的起始偏移。
// [E倒找文本] 直接返回从 0 起算的偏移，未找到均返回 -1。
// [New文本型数组] 创建的数组也使用从 0 开始的下标。
//
// # 文件和系统
//
// [E写到文件] 覆盖写入，保留原内容并另起一行可用 [E文件追加文本]。
// 需要错误详情时，请核对返回值。部分读取函数会忽略底层错误。
// [E置当前目录]、[E写环境变量] 和 [E结束] 会影响整个进程。
package ecore
