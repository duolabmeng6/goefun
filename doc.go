// Package goefun 是 GoEfun 易函数的文档入口。各项功能由子包提供，
// 使用时直接导入相应的子包。
//
// # 常用包
//
//   - [core] 提供易语言风格的中文函数，涵盖文本、时间、编码和文件操作。
//   - [text] 按 Unicode 码点计算文本长度、查找和截取文本。
//   - [httpclient] 发送 HTTP 请求，读取响应状态和响应头。
//   - [jsondoc] 读写 JSON 数据，也可载入 YAML、TOML 和 INI 配置。
//
// # 文本位置
//
// E寻找文本 的结果从 1 开始，E倒找文本 和 E取文本中间 的偏移从 0 开始。
// 两种查找均在未命中时返回 -1。正向查找成功后，先将返回值减 1 再用于截取。
//
// [core]: https://pkg.go.dev/github.com/duolabmeng6/goefun/v3/core
// [text]: https://pkg.go.dev/github.com/duolabmeng6/goefun/v3/text
// [httpclient]: https://pkg.go.dev/github.com/duolabmeng6/goefun/v3/httpclient
// [jsondoc]: https://pkg.go.dev/github.com/duolabmeng6/goefun/v3/jsondoc
package goefun
