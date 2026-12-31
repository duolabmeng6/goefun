package ini

import (
	"cmp"
	"fmt"
	"strings"
	"sync/atomic"

	"gopkg.in/ini.v1"
)

// loaded 让复制出的配置引用同一份文件和查询结果。整份重载时一同替换。
type loaded struct {
	*ini.File
	miss atomic.Pointer[missing]
}

// missing 只记最后一次缺少节或键的查询和继承值，默认值仍由每次调用提供。
type missing struct{ section, name, inherited string }

// E配置项 保存已解析的 INI 配置和后续加载选项。读写前应先成功加载配置。写入或重载时，调用方须与其他访问互斥。
type E配置项 struct {
	cfg   *loaded
	忽略大小写 bool
}

// New配置项 从 INI 文本创建配置对象，第二个参数为 false 时忽略节名和键名的大小写。
//
// 构造函数不会返回解析错误。输入不确定时，可先对零值对象调用 [E配置项.E加载配置项从内存] 并检查结果。
func New配置项(配置项数据 string, 是否区分大小写 bool) *E配置项 {
	o := &E配置项{忽略大小写: !是否区分大小写}
	o.E加载配置项从内存(配置项数据)
	return o
}

// E设置节名不区分大小写 将后续加载设为不区分节名和键名的大小写。不会重新解析已加载的内容。
func (c *E配置项) E设置节名不区分大小写() {
	c.忽略大小写 = true
}

// E加载配置项从文件 从指定文件重新加载 INI。失败时打印错误、返回 false 并保留上次成功加载的内容。
func (c *E配置项) E加载配置项从文件(fileapth string) bool {
	return c.加载(fileapth, "配置项加载失败: ")
}

// E加载配置项从内存 解析 INI 文本并替换现有配置。失败时打印错误、返回 false 并保留上次成功加载的内容。
func (c *E配置项) E加载配置项从内存(v string) bool {
	return c.加载([]byte(v), "配置项加载失败:")
}

// 加载 用当前选项解析文件路径或内存字节，成功后再替换当前内容。
func (c *E配置项) 加载(来源 any, 错误前缀 string) bool {
	cfg, err := ini.LoadSources(ini.LoadOptions{
		IgnoreInlineComment:      true,
		SpaceBeforeInlineComment: true,
		Insensitive:              c.忽略大小写,
	}, 来源)
	if err != nil {
		fmt.Println(错误前缀, err)
		return false
	}
	c.cfg = &loaded{File: cfg}
	return true
}

// E读配置项 读取指定节中的键。子节可以继承上级的同名键。缺少值或值为空时返回默认文本，不创建节或键。
func (c *E配置项) E读配置项(节名称 string, 配置项名称 string, 默认文本 string) string {
	if m := c.cfg.miss.Load(); m != nil && m.section == 节名称 && m.name == 配置项名称 {
		return cmp.Or(m.inherited, 默认文本)
	}
	// GetKey 会查找已有节的上级。整节缺少时，从最近的已存在上级开始查。
	var inherited string
	for name := 节名称; ; {
		if section, e := c.cfg.GetSection(name); e == nil {
			if k, e := section.GetKey(配置项名称); e == nil {
				inherited = k.String()
				if name == 节名称 {
					return cmp.Or(inherited, 默认文本)
				}
			}
			break
		}
		i := strings.LastIndexByte(name, '.')
		if i < 0 {
			break
		}
		name = name[:i]
	}
	// 只保留名称本身，调用方传来的子串可能来自很大的配置文本。
	c.cfg.miss.Store(&missing{strings.Clone(节名称), strings.Clone(配置项名称), inherited})
	return cmp.Or(inherited, 默认文本)
}

// E写配置项 在内存中设置指定节自己的键值，子节的修改不会覆盖上级。项名为空时返回 false。需要持久化时再调用 [E配置项.E写到文件]。
func (c *E配置项) E写配置项(节名称 string, 配置项名称 string, 设置文本 string) bool {
	if 配置项名称 == "" {
		return false
	}
	// 大小写别名和任意层级的子节都可能受这次写入影响。
	if c.cfg.miss.Load() != nil {
		c.cfg.miss.Store(nil)
	}
	// Key 可能返回上级的项。显式写入子节，普通节仍可按键名直接更新。
	section := c.cfg.Section(节名称)
	if strings.Contains(节名称, ".") {
		_, err := section.NewKey(配置项名称, 设置文本)
		return err == nil
	}
	section.Key(配置项名称).SetValue(设置文本)
	return true
}

// E写到文件 将当前配置保存到指定文件。函数忽略保存错误，需要确认结果时请回读文件。
func (c *E配置项) E写到文件(fileapth string) {
	c.cfg.SaveTo(fileapth)
}

// E取节名 按配置中的顺序返回节名，略过默认节。
func (c *E配置项) E取节名() []string {
	return c.cfg.SectionStrings()[1:]
}

// E取项名 返回指定节中的键名列表，缺少对应节时返回空列表，不新建节。
func (c *E配置项) E取项名(节名称 string) []string {
	section, err := c.cfg.GetSection(节名称)
	if err != nil {
		return []string{}
	}
	return section.KeyStrings()
}
