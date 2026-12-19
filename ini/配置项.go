package ini

import (
	"fmt"

	"gopkg.in/ini.v1"

	"github.com/duolabmeng6/goefun/v3/convert"
)

// E配置项 保存已解析的 INI 配置和后续加载选项。读写前应先成功加载配置。
type E配置项 struct {
	cfg     *ini.File
	节名区分大小写 bool
}

// New配置项 从 INI 文本创建配置对象，第二个参数为 false 时忽略节名和键名的大小写。
//
// 构造函数不会返回解析错误。输入不确定时，可先对零值对象调用 [E配置项.E加载配置项从内存] 并检查结果。
func New配置项(配置项数据 string, 是否区分大小写 bool) *E配置项 {
	o := new(E配置项)

	if 是否区分大小写 == false {
		o.E设置节名不区分大小写()
	}

	o.E加载配置项从内存(配置项数据)
	return o
}

// E设置节名不区分大小写 将后续加载设为不区分节名和键名的大小写。不会重新解析已加载的内容。
func (this *E配置项) E设置节名不区分大小写() {
	this.节名区分大小写 = true
}

// E加载配置项从文件 从指定文件重新加载 INI。失败时打印错误并返回 false，成功后才能继续读写配置。
func (this *E配置项) E加载配置项从文件(fileapth string) bool {
	var err error

	this.cfg, err = ini.LoadSources(ini.LoadOptions{
		IgnoreInlineComment:      true,
		SpaceBeforeInlineComment: true,
		Insensitive:              this.节名区分大小写,
	}, fileapth)

	if err != nil {
		fmt.Println("配置项加载失败: ", err)
		return false
	}
	return true
}

// E加载配置项从内存 解析 INI 文本并替换现有配置。解析失败时打印错误并返回 false。
func (this *E配置项) E加载配置项从内存(v string) bool {
	var err error

	this.cfg, err = ini.LoadSources(ini.LoadOptions{
		IgnoreInlineComment:      true,
		SpaceBeforeInlineComment: true,
		Insensitive:              this.节名区分大小写,
	}, convert.E到字节集(v))

	if err != nil {
		fmt.Println("配置项加载失败:", err)
		return false
	}
	return true
}

// E读配置项 读取指定节中的键。键不存在或值为空串时返回默认文本。
func (this *E配置项) E读配置项(节名称 string, 配置项名称 string, 默认文本 string) string {
	v := this.cfg.Section(节名称).Key(配置项名称).String()
	if v == "" {
		return 默认文本
	}
	return v
}

// E写配置项 在内存中设置指定节的键值，成功返回 true。需要持久化时再调用 [E配置项.E写到文件]。
func (this *E配置项) E写配置项(节名称 string, 配置项名称 string, 设置文本 string) bool {
	this.cfg.Section(节名称).Key(配置项名称).SetValue(设置文本)
	return true
}

// E写到文件 将当前配置保存到指定文件。函数忽略保存错误，需要确认结果时请回读文件。
func (this *E配置项) E写到文件(fileapth string) {
	this.cfg.SaveTo(fileapth)
}

// E取节名 按配置中的顺序返回节名，略过默认节。
func (this *E配置项) E取节名() []string {
	names := this.cfg.SectionStrings()
	names = append(names[:0], names[1:]...)
	return names
}

// E取项名 返回指定节中的键名列表，缺少对应节时没有条目。
func (this *E配置项) E取项名(节名称 string) []string {
	names := this.cfg.Section(节名称).KeyStrings()
	return names
}
