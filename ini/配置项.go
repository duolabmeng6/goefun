package ini

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// E配置项 保存已解析的 INI 配置和后续加载选项。读写前应先成功加载配置。
type E配置项 struct {
	cfg   *ini.File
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
func (this *E配置项) E设置节名不区分大小写() {
	this.忽略大小写 = true
}

// E加载配置项从文件 从指定文件重新加载 INI。失败时打印错误并返回 false，成功后才能继续读写配置。
func (this *E配置项) E加载配置项从文件(fileapth string) bool {
	return this.加载(fileapth, "配置项加载失败: ")
}

// E加载配置项从内存 解析 INI 文本并替换现有配置。解析失败时打印错误并返回 false。
func (this *E配置项) E加载配置项从内存(v string) bool {
	return this.加载([]byte(v), "配置项加载失败:")
}

// 加载 用当前选项解析文件路径或内存字节，失败时按调用方的前缀打印错误。
func (this *E配置项) 加载(来源 any, 错误前缀 string) bool {
	var err error
	this.cfg, err = ini.LoadSources(ini.LoadOptions{
		IgnoreInlineComment:      true,
		SpaceBeforeInlineComment: true,
		Insensitive:              this.忽略大小写,
	}, 来源)
	if err != nil {
		fmt.Println(错误前缀, err)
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
	return append(names[:0], names[1:]...)
}

// E取项名 返回指定节中的键名列表，缺少对应节时没有条目。
func (this *E配置项) E取项名(节名称 string) []string {
	return this.cfg.Section(节名称).KeyStrings()
}
