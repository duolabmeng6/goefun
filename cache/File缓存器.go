package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/duolabmeng6/goefun/v3/datetime"
	"github.com/duolabmeng6/goefun/v3/file"
)

// File缓存器 用本地文件保存 JSON 记录。
type File缓存器 struct {
	互斥锁  sync.Mutex
	存储路径 string
}

// NewFile缓存器 创建一个以文件存储 JSON 的缓存。目录与键直接拼接，目录应以路径分隔符结尾，只使用受控文件名作为键。
func NewFile缓存器(存储路径 string) *File缓存器 {
	return &File缓存器{
		互斥锁:  sync.Mutex{},
		存储路径: 存储路径,
	}
}

// Set 以 JSON 写入值和按秒计算的到期时间，覆盖同名文件。编码或写入失败返回错误。
func (fc *File缓存器) Set(key string, value interface{}, 倒计时秒数 int64) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径 := fc.存储路径 + key
	缓存数据 := &缓存数据{
		DataType: fmt.Sprintf("%T", value),
		Data:     value,
		EndTime:  datetime.E取时间戳() + 倒计时秒数,
	}
	// 缓存数据 转换为json保存
	内容, err := json.Marshal(缓存数据)
	if err != nil {
		return err
	}
	err = file.E写到文件(文件路径, 内容)
	if err != nil {
		return err
	}
	return nil
}

// Get 读取并解码缓存文件。未找到、数据损坏或过期时返回错误，过期时尝试删除文件。JSON 数字通常读作 float64。
func (fc *File缓存器) Get(key string) (interface{}, error) {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径 := fc.存储路径 + key
	内容 := file.E读入文件(文件路径)
	if len(内容) == 0 {
		return nil, errors.New("缓存不存在")
	}
	缓存数据 := &缓存数据{}
	err := json.Unmarshal(内容, 缓存数据)
	if err != nil {
		return nil, err
	}
	//检查 缓存数据.EndTime 是否过期
	if 缓存数据.EndTime < datetime.E取时间戳() {
		//log.Fatalln("缓存已过期", 文件路径)
		_ = file.E删除文件(文件路径)
		return nil, errors.New(("缓存已过期"))
	}

	return 缓存数据.Data, nil
}

// Del 删除键对应的文件并返回文件系统错误。请只传入可信文件名。
func (fc *File缓存器) Del(key string) error {
	fc.互斥锁.Lock()
	defer fc.互斥锁.Unlock()

	文件路径 := fc.存储路径 + key

	return file.E删除文件(文件路径)
}
