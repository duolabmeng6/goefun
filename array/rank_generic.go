//go:build !amd64 || purego || asan || msan

package array

// rankIndex 在纯 Go 构建和其他架构上使用分层排名索引。
type rankIndex = rankTree
