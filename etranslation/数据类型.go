// Package etranslation 提供翻译服务注册、区域标识映射和基于字符的语言识别。
//
// 构造服务不会发送文本，调用具体翻译方法可能访问第三方服务或启动系统工具。
// 网页接口及部分 SDK 使用旧的服务约定，未必能识别业务错误。调用方应检查错误及译文。
// 部分请求使用 ehttp，需留意证书校验、地址和响应日志，避免传入敏感内容。
package etranslation

// 翻译模块 规定各翻译服务的配置查询和文本转换方法。
type 翻译模块 interface {

	// E取初始化参数 按服务约定返回初始化所需的参数名称。
	E取初始化参数() []string

	// E翻译 从指定源语言翻译到目标语言，返回译文和错误。
	E翻译(text, from, to string) (string, error)
}

// E翻译 按名称管理翻译服务。实例的注册表不能并发读写。
type E翻译 struct {
	服务 map[string]翻译模块
}

// New翻译 创建空的翻译服务注册表。使用 [E翻译.E注册服务] 添加所需的模块。
func New翻译() *E翻译 {
	return &E翻译{
		服务: make(map[string]翻译模块),
	}
}

// E注册服务 将翻译模块注册到指定名称，同名注册会替换原模块。应在并发读取前完成注册，服务实例不能为 nil。
func (t *E翻译) E注册服务(name string, service 翻译模块) {
	t.服务[name] = service
}

// E取翻译模块 根据注册名查找模块，未注册时返回 nil。调用模块前请检查结果。
func (t *E翻译) E取翻译模块(name string) 翻译模块 {
	return t.服务[name]
}

// E模块是否存在 检查名称是否已经注册。只检查键是否存在，不验证服务配置或网络可用性。
func (t *E翻译) E模块是否存在(name string) bool {
	_, ok := t.服务[name]
	return ok
}

// E列出翻译模块 返回当前注册名称的切片，顺序不固定。需要稳定顺序时请自行排序。
func (t *E翻译) E列出翻译模块() []string {
	模块列表 := make([]string, 0, len(t.服务))
	for name := range t.服务 {
		模块列表 = append(模块列表, name)
	}
	return 模块列表
}

// 翻译模块初始化参数 保存模块名称与构造时需要的参数名。
type 翻译模块初始化参数 struct {
	Name   string
	Params []string `json:"params"`
}

// E列出翻译模块和初始化参数 返回各服务的注册名及所需参数名称，不包含实际凭据。顺序不固定，所有已注册模块必须可以调用。
func (t *E翻译) E列出翻译模块和初始化参数() []翻译模块初始化参数 {
	模块列表 := make([]翻译模块初始化参数, 0, len(t.服务))
	for name, s := range t.服务 {
		模块 := 翻译模块初始化参数{
			Name:   name,
			Params: s.E取初始化参数(),
		}

		模块列表 = append(模块列表, 模块)
	}

	return 模块列表
}
