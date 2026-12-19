// Package translate 提供翻译服务注册、区域标识映射和基于字符的语言识别。
//
// 按需导入子包并调用 [E翻译.E注册服务]。构造注册表、识别语言和列出参数均不发送文本。
// 调用具体服务时，请核对目标地址、数据使用条款及凭据要求。
package translate

import (
	"sort"
	"sync"
)

// E翻译模块 规定各翻译服务的配置查询和文本转换方法。
type E翻译模块 interface {
	// E取初始化参数 按服务约定返回初始化所需的参数名称。
	E取初始化参数() []string
	// E翻译 从指定源语言翻译到目标语言，返回译文和错误。
	E翻译(text, from, to string) (string, error)
}

// E翻译 按名称管理翻译服务。零值可用，首次使用后不能复制。
// 注册与查找可以并发调用，具体翻译服务的并发约束由各自实现决定。
type E翻译 struct {
	mu sync.RWMutex
	服务 map[string]E翻译模块
}

// New翻译 创建空的翻译服务注册表。使用 [E翻译.E注册服务] 添加所需的模块。
func New翻译() *E翻译 { return &E翻译{} }

// E注册服务 按名称注册或替换服务，传入 nil 接口时移除该名称。
func (t *E翻译) E注册服务(name string, service E翻译模块) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if service == nil {
		delete(t.服务, name)
		return
	}
	if t.服务 == nil {
		t.服务 = make(map[string]E翻译模块)
	}
	t.服务[name] = service
}

// E取翻译模块 根据注册名查找模块，未注册时返回 nil。调用模块前请检查结果。
func (t *E翻译) E取翻译模块(name string) E翻译模块 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.服务[name]
}

// E模块是否存在 检查名称是否已经注册。只检查注册情况，不验证服务配置或网络可用性。
func (t *E翻译) E模块是否存在(name string) bool {
	return t.E取翻译模块(name) != nil
}

// E列出翻译模块 返回按名称升序排列的注册快照。
func (t *E翻译) E列出翻译模块() []string {
	t.mu.RLock()
	names := make([]string, 0, len(t.服务))
	for name := range t.服务 {
		names = append(names, name)
	}
	t.mu.RUnlock()
	sort.Strings(names)
	return names
}

// E翻译模块初始化参数 保存模块名称与构造时需要的参数名。
type E翻译模块初始化参数 struct {
	Name   string
	Params []string `json:"params"`
}

// E列出翻译模块和初始化参数 按注册名升序列出服务和参数名称，不包含实际凭据。
// 先复制服务引用再读取参数，服务可在回调中重新注册。
func (t *E翻译) E列出翻译模块和初始化参数() []E翻译模块初始化参数 {
	t.mu.RLock()
	snapshot := make(map[string]E翻译模块, len(t.服务))
	for name, service := range t.服务 {
		snapshot[name] = service
	}
	t.mu.RUnlock()
	modules := make([]E翻译模块初始化参数, 0, len(snapshot))
	for name, service := range snapshot {
		params := service.E取初始化参数()
		if params != nil {
			params = append([]string{}, params...)
		}
		modules = append(modules, E翻译模块初始化参数{Name: name, Params: params})
	}
	sort.Slice(modules, func(i, j int) bool { return modules[i].Name < modules[j].Name })
	return modules
}
