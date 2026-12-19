// Package idgenerator 生成雪花 ID，并在整数和不同编码的文本之间转换。
//
// 用 [E创建] 为各节点分配不同编号，复用返回的生成器取得后续 ID。
// [EID到文本] 和 [E文本到ID] 应使用相同的编码格式。
package idgenerator

import (
	"github.com/bwmarrin/snowflake"
)

// EID编码格式 指定 ID 和文本之间的转换规则。
type EID编码格式 int

const (
	E文本    EID编码格式 = 0  // 直接转换到文本
	Base2  EID编码格式 = 2  // Base2文本编码格式
	Base32 EID编码格式 = 32 // Base32文本编码格式
	Base36 EID编码格式 = 36 // Base36文本编码格式
	Base58 EID编码格式 = 58 // Base58文本编码格式
	Base64 EID编码格式 = 64 // Base64文本编码格式
)

// E雪花算法类 保存一个节点的雪花 ID 生成器。可由多个协程共享。
type E雪花算法类 struct {
	node *snowflake.Node
}

// E创建 用节点编号创建雪花 ID 生成器。默认有效编号为 0 到 1023，越界返回错误。
//
// 同一系统中同时运行的不同节点应分配不同编号。
func E创建(结点ID int64) (*E雪花算法类, error) {
	node, err := snowflake.NewNode(结点ID)
	if err != nil {
		return nil, err
	}
	return &E雪花算法类{node: node}, nil
}

// E取ID 返回此节点生成的下一个整数 ID。应复用 [E创建] 返回的生成器。
func (e *E雪花算法类) E取ID() int64 {
	return e.node.Generate().Int64()
}

// EID到文本 以指定编码返回 ID 的文本形式，未识别的格式使用十进制。
func EID到文本(ID值 int64, 编码格式 EID编码格式) string {
	id := snowflake.ID(ID值)
	switch 编码格式 {
	case Base2:
		return id.Base2()
	case Base32:
		return id.Base32()
	case Base36:
		return id.Base36()
	case Base58:
		return id.Base58()
	case Base64:
		return id.Base64()
	default:
		return id.String()
	}
}

// E文本到ID 按指定编码解析 ID，失败时返回 0 和错误，未识别的格式按十进制解析。
func E文本到ID(ID文本 string, 编码格式 EID编码格式) (int64, error) {
	var id snowflake.ID
	var err error
	switch 编码格式 {
	case Base2:
		id, err = snowflake.ParseBase2(ID文本)
	case Base32:
		id, err = snowflake.ParseBase32([]byte(ID文本))
	case Base36:
		id, err = snowflake.ParseBase36(ID文本)
	case Base58:
		id, err = snowflake.ParseBase58([]byte(ID文本))
	case Base64:
		id, err = snowflake.ParseBase64(ID文本)
	default:
		id, err = snowflake.ParseString(ID文本)
	}
	if err != nil {
		return 0, err
	}
	return id.Int64(), nil
}
