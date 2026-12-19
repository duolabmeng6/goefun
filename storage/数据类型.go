package storage

// E文件储存接口 定义文件与对象存储后端的共同操作。
type E文件储存接口 interface {

	// Put 将值写入指定键，返回后端写入错误。
	Put(key string, data interface{}) error

	// Get 读取指定键的内容，错误处理取决于所选后端。
	Get(key string) ([]byte, error)

	// Delete 删除指定键并返回后端错误。
	Delete(key string) error

	// Move 将源键移动到目标键，返回是否成功及可能的错误。
	Move(key string, tokey string) (bool, error)

	// Copy 把源键复制到目标键，返回是否成功及可能的错误。
	Copy(key string, tokey string) (bool, error)

	// Exists 查询指定键是否存在，需先检查后端错误。
	Exists(key string) (bool, error)

	// Size 获取指定键的字节数。错误和缺失时的返回值由后端决定。
	Size(key string) (int64, error)

	// List 按目录或对象前缀列出键名，范围与分页由后端决定。
	List(key string) ([]string, error)

	// MimeType 获取后端报告或推测的 MIME 类型。
	MimeType(key string) (string, error)
}
