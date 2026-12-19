// Package idgenerator 提供基于雪花算法的唯一ID生成功能
package idgenerator

import (
	"github.com/bwmarrin/snowflake"
)

// EID编码格式 定义了ID的具体文本编码格式
type EID编码格式 int

const (
	E文本    EID编码格式 = 0  // 直接转换到文本
	Base2  EID编码格式 = 2  // Base2文本编码格式
	Base32 EID编码格式 = 32 // Base32文本编码格式
	Base36 EID编码格式 = 36 // Base36文本编码格式
	Base58 EID编码格式 = 58 // Base58文本编码格式
	Base64 EID编码格式 = 64 // Base64文本编码格式
)

// E雪花算法类 提供基于雪花算法的ID生成功能
// 雪花算法(Snowflake)是twitter公司内部分布式项目采用的ID生成算法
// Snowflake算法产生是为了满足Twitter每秒上万条消息的请求,每条消息都必须分配一条唯一的id,
// 这些id还需要一些大致的顺序(方便客户端排序),并且在分布式系统中不同机器产生的 ID 必须不同
// 本类支持在多线程环境中安全使用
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
