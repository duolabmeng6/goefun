// Package storage 封装本地文件读写、对象存储和按名称选择存储后端的操作。
//
// 包外的本地操作可从 [New本地文件储存器] 开始。云端配置类型和注册方法目前仅在包内可见。
package storage

// 文件储存类 保存多个后端和当前选择的名称。
type 文件储存类 struct {
	文件储存类 map[string]文件储存接口
	当前储存器 string
}

// New文件储存类 创建空的后端注册表，并把指定名称设为当前后端。尚未注册对应后端时读写会 panic。
//
// 注册方法“设置储存器”目前仅在包内可见。包外可直接使用 [New本地文件储存器] 读写本地文件。
func New文件储存类(默认储存器 string) *文件储存类 {
	return &文件储存类{
		文件储存类: make(map[string]文件储存接口),
		当前储存器: 默认储存器,
	}
}

// 设置储存器 按名称注册或替换后端，返回同一实例。共享此注册表的选择器也会看到更新。
func (c *文件储存类) 设置储存器(储存器名称 string, disk 文件储存接口) *文件储存类 {
	c.文件储存类[储存器名称] = disk
	return c
}

// Disk 返回以指定名称为当前后端的新实例。原实例保持不变，两者共享注册表。名称不存在时会在操作文件时 panic。
func (c *文件储存类) Disk(储存器名称 string) *文件储存类 {
	return &文件储存类{
		文件储存类: c.文件储存类,
		当前储存器: 储存器名称,
	}
}

// E储存器 选择指定后端并返回共享注册表的新实例，不改变当前实例。未注册名称在首次操作时会 panic。
func (c *文件储存类) E储存器(储存器名称 string) *文件储存类 {
	return &文件储存类{
		文件储存类: c.文件储存类,
		当前储存器: 储存器名称,
	}
}

// getDisk 返回当前名称对应的后端。未注册时会 panic，应在文件操作前完成配置。
func (c *文件储存类) getDisk() 文件储存接口 {
	if _, ok := c.文件储存类[c.当前储存器]; !ok {
		panic("没有设置储存器")
	}
	return c.文件储存类[c.当前储存器]
}

// Put 通过当前后端将值写入指定键，返回后端写入错误。
func (c *文件储存类) Put(key string, value interface{}) error {
	return c.getDisk().Put(key, value)
}

// Get 通过当前后端读取指定键的内容，错误处理取决于所选后端。
func (c *文件储存类) Get(key string) ([]byte, error) {
	return c.getDisk().Get(key)
}

// Delete 通过当前后端删除指定键并返回后端错误。
func (c *文件储存类) Delete(key string) error {
	return c.getDisk().Delete(key)
}

// Move 通过当前后端将源键移动到目标键，返回是否成功及可能的错误。
func (c *文件储存类) Move(key string, tokey string) (bool, error) {
	return c.getDisk().Move(key, tokey)
}

// Copy 通过当前后端把源键复制到目标键，返回是否成功及可能的错误。
func (c *文件储存类) Copy(key string, tokey string) (bool, error) {
	return c.getDisk().Copy(key, tokey)
}

// Exists 通过当前后端查询指定键是否存在，需先检查后端错误。
func (c *文件储存类) Exists(key string) (bool, error) {
	return c.getDisk().Exists(key)
}

// Size 通过当前后端获取指定键的字节数。错误和缺失时的返回值由后端决定。
func (c *文件储存类) Size(key string) (int64, error) {
	return c.getDisk().Size(key)
}

// List 通过当前后端按目录或对象前缀列出键名，范围与分页由后端决定。
func (c *文件储存类) List(key string) ([]string, error) {
	return c.getDisk().List(key)
}

// MimeType 通过当前后端获取后端报告或推测的 MIME 类型。
func (c *文件储存类) MimeType(key string) (string, error) {
	return c.getDisk().MimeType(key)
}

// E保存文件 委托已注册的当前后端将值写入指定键，返回后端写入错误。
func (c *文件储存类) E保存文件(key string, value interface{}) error {
	return c.getDisk().Put(key, value)
}

// E获取文件 委托已注册的当前后端读取指定键的内容，错误处理取决于所选后端。
func (c *文件储存类) E获取文件(key string) ([]byte, error) {
	return c.getDisk().Get(key)
}

// E删除文件 委托已注册的当前后端删除指定键并返回后端错误。
func (c *文件储存类) E删除文件(key string) error {
	return c.getDisk().Delete(key)
}

// E移动文件 委托已注册的当前后端将源键移动到目标键，返回是否成功及可能的错误。
func (c *文件储存类) E移动文件(key string, tokey string) (bool, error) {
	return c.getDisk().Move(key, tokey)
}

// E复制文件 委托已注册的当前后端把源键复制到目标键，返回是否成功及可能的错误。
func (c *文件储存类) E复制文件(key string, tokey string) (bool, error) {
	return c.getDisk().Copy(key, tokey)
}

// E文件是否存在 委托已注册的当前后端查询指定键是否存在，需先检查后端错误。
func (c *文件储存类) E文件是否存在(key string) (bool, error) {
	return c.getDisk().Exists(key)
}

// E获取文件大小 委托已注册的当前后端获取指定键的字节数。错误和缺失时的返回值由后端决定。
func (c *文件储存类) E获取文件大小(key string) (int64, error) {
	return c.getDisk().Size(key)
}

// E获取文件列表 委托已注册的当前后端按目录或对象前缀列出键名，范围与分页由后端决定。
func (c *文件储存类) E获取文件列表(key string) ([]string, error) {
	return c.getDisk().List(key)
}

// E获取文件类型 委托已注册的当前后端获取后端报告或推测的 MIME 类型。
func (c *文件储存类) E获取文件类型(key string) (string, error) {
	return c.getDisk().MimeType(key)
}
