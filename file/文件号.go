package file

import (
	"io"
	"math"
	"os"
	"sync"
	"sync/atomic"
)

// 打开方式。默认使用 E读写。
const (
	E读入 = iota + 1 // 只读，文件必须已存在。
	E写出            // 只写，文件必须已存在。
	E读写            // 读写，文件必须已存在。
	E重写            // 只写，创建文件或清空原内容。
	E改写            // 只写，创建文件或保留原内容。
	E改读            // 读写，创建文件或保留原内容。
)

// 共享方式。默认使用 E无限制。
const (
	E无限制 = iota + 1
	E禁止读
	E禁止写
	E禁止读写
)

// 移动读写位置的起点。默认从 E文件首 开始。
const (
	E文件首 = iota + 1
	E文件尾
	E现行位置
)

type 文件组 struct {
	sync.Mutex
	标识 os.FileInfo
	成员 map[*打开项]bool
}

type 打开项 struct {
	号      int // 发布后不再改变，供并发读取验证槽位。
	组      *文件组
	磁盘     *os.File
	本机锁    bool
	权限, 禁止 uint8  // 各用低两位表示读和写，关闭时权限清零。
	行预读    uint16 // 下一次读行的首块长度提示，持有文件组锁时读写，不保存预读内容。
	预读上界   int    // 上次查得的长度只限制首块大小。每次读行仍须重新读取并校验可访问范围。
	保护     *文件保护
	内存     []byte // 内存文件和加密文件使用切片内容，普通磁盘文件只借用容量作为临时缓冲。
	原文     string // 内存文件首次整段写入时的不可变内容，与可写切片互斥。
	位置     int
	锁      []区间
}

type 区间 struct{ 首, 尾 int }

// 最近文件 免去常用文件每次读取时争用全局读锁。只有登记和关闭时写入，冲突回退到完整文件表。
var 最近文件 [64]atomic.Pointer[打开项]

var 文件表 = struct {
	sync.RWMutex
	下一个 int
	项   map[int]*打开项
}{项: make(map[int]*打开项)}

// E打开文件 从文件首打开普通文件。成功返回正整数文件号，失败返回 0。
//
// 可依次指定打开方式、共享方式，默认值为 [E读写] 和 [E无限制]。
// 如需自动创建且保留原数据，请传 [E改读]。仅 [E重写] 会清空已有内容。
// Windows 使用系统共享位，Linux 使用文件描述锁协调本包的调用，其他系统只限制进程内文件号。
// 用完请调用 [E关闭文件]。
func E打开文件(文件名 string, 选项 ...int) int {
	方式, 共享 := E读写, E无限制
	if len(选项) > 0 {
		方式 = 选项[0]
	}
	if len(选项) > 1 {
		共享 = 选项[1]
	}
	if len(选项) > 2 || 方式 < E读入 || 方式 > E改读 || 共享 < E无限制 || 共享 > E禁止读写 {
		return 0
	}
	return 打开磁盘(文件名, 方式, 共享, nil)
}

// 打开磁盘 检查访问方式并在同一个文件表中登记普通文件和加密文件。
func 打开磁盘(文件名 string, 方式, 共享 int, 保护 *文件保护) int {
	if info, err := os.Stat(文件名); err == nil && !info.Mode().IsRegular() {
		return 0
	}
	// 暂不截断，避免共享检查失败时改动旧数据。
	权限 := [...]uint8{0, E读入, E写出, E读写, E写出, E写出, E读写}[方式]
	标志 := [...]int{0, os.O_RDONLY, os.O_WRONLY, os.O_RDWR}[权限]
	if 方式 >= E重写 {
		标志 |= os.O_CREATE
	}
	perm := os.FileMode(0666)
	if 保护 != nil {
		perm = 0600
		if 权限 == E写出 {
			标志 = 标志&^os.O_WRONLY | os.O_RDWR
		}
	}
	f, err := 本机打开(文件名, 标志, perm, 共享)
	if err != nil {
		return 0
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return 0
	}
	h := &打开项{磁盘: f, 保护: 保护, 权限: 权限, 禁止: uint8(共享 - 1)}
	号 := 登记(h, info, 方式 == E重写)
	if 号 == 0 {
		f.Close()
	}
	return 号
}

// E打开内存文件 创建可读写的空内存文件，返回文件号。关闭时释放内容。
// 单个内存文件最多容纳 256 MiB，超过限制的写入失败。
func E打开内存文件() int {
	// 每个内存文件只对应一个文件号，无需共享成员表。
	文件表.Lock()
	defer 文件表.Unlock()
	return 发布(&打开项{权限: E读写, 组: &文件组{}})
}

// 登记 找到同一底层文件的共享锁，先检查每对文件号的权限再执行重写。
func 登记(h *打开项, info os.FileInfo, 清空 bool) int {
	文件表.Lock()
	defer 文件表.Unlock()
	for _, other := range 文件表.项 {
		if other.组.标识 != nil && os.SameFile(info, other.组.标识) {
			h.组 = other.组
			break
		}
	}
	if h.组 == nil {
		h.组 = &文件组{标识: info, 成员: map[*打开项]bool{}}
	}
	h.组.Lock()
	defer h.组.Unlock()
	for other := range h.组.成员 {
		if other.禁止&h.权限 != 0 || h.禁止&other.权限 != 0 || (清空 && len(other.锁) > 0) {
			return 0
		}
	}
	if !h.登记共享(清空) {
		return 0
	}
	if h.保护 != nil {
		if !h.加载密文(清空) {
			return 0
		}
	} else if 清空 && h.磁盘.Truncate(0) != nil {
		return 0
	}
	h.组.成员[h] = true
	return 发布(h)
}

// 发布 由持有文件表写锁的调用者分配文件号，初始化完成后再允许其他协程取得它。
func 发布(h *打开项) int {
	for {
		文件表.下一个++
		if 文件表.下一个 <= 0 {
			文件表.下一个 = 1
		}
		if 文件表.项[文件表.下一个] == nil {
			break
		}
	}
	h.号 = 文件表.下一个
	文件表.项[h.号] = h
	最近文件[h.号%len(最近文件)].Store(h)
	return h.号
}

// 取得 锁住文件组并确认文件号仍有效。调用方须在命令结束时解锁。
func 取得(号 int) *打开项 {
	if 号 <= 0 {
		return nil
	}
	h := 最近文件[号%len(最近文件)].Load()
	if h == nil || h.号 != 号 {
		文件表.RLock()
		h = 文件表.项[号]
		文件表.RUnlock()
	}
	if h != nil {
		h.组.Lock()
		if h.权限 == 0 {
			h.组.Unlock()
			return nil
		}
	}
	return h
}

// 关闭 在持有文件表写锁时撤销文件号和它持有的所有区域锁。
func 关闭(号 int, h *打开项) {
	h.组.Lock()
	defer h.组.Unlock()
	最近文件[号%len(最近文件)].CompareAndSwap(h, nil)
	delete(文件表.项, 号)
	h.权限 = 0 // 已从表中取出旧指针的调用仍须持有组锁并检查该标记。
	delete(h.组.成员, h)
	if h.磁盘 != nil {
		h.磁盘.Close()
	}
	h.内存, h.原文 = nil, ""
}

// E关闭文件 关闭当前使用指定号码的文件并释放锁。未登记的号码会被忽略。
// 关闭后应丢弃该号码，分配器到达 int 上限后可以重新使用空号。
func E关闭文件(文件号 int) {
	文件表.Lock()
	defer 文件表.Unlock()
	if h := 文件表.项[文件号]; h != nil {
		关闭(文件号, h)
	}
}

// E关闭所有文件 关闭本进程中由本包登记的全部文件号，包括其他协程打开的文件。
// 不影响直接用 os.Open 等函数打开的文件。
func E关闭所有文件() {
	文件表.Lock()
	defer 文件表.Unlock()
	for 号, h := range 文件表.项 {
		关闭(号, h)
	}
}

// 长度 重新查询磁盘长度，避免其他文件号写入后的缓存过期。
func (h *打开项) 长度() int {
	if h.磁盘 == nil || h.保护 != nil {
		return len(h.内存) + len(h.原文)
	}
	n, err := 磁盘长度(h.磁盘)
	if err != nil || n > math.MaxInt {
		return -1
	}
	return int(n)
}

// E取文件长度 返回文件的字节数。文件号无效或长度超出 int 范围时返回 -1。
func E取文件长度(文件号 int) int {
	h := 取得(文件号)
	if h == nil {
		return -1
	}
	defer h.组.Unlock()
	return h.长度()
}

// E取读写位置 返回下次读写的字节位置，从 0 开始。文件号无效时返回 -1。
func E取读写位置(文件号 int) int {
	h := 取得(文件号)
	if h == nil {
		return -1
	}
	defer h.组.Unlock()
	return h.位置
}

// E移动读写位置 以字节为单位移动，成功返回 true。参数可传距离，或起点和距离。
//
// 起点可选 [E文件首]、[E文件尾] 或 [E现行位置]，默认从文件首计起。
// 允许移动到末尾之后，负位置或整数溢出会失败并保持原位置。
func E移动读写位置(文件号 int, 参数 ...int) bool {
	h := 取得(文件号)
	if h == nil {
		return false
	}
	defer h.组.Unlock()
	起点 := E文件首
	if len(参数) == 2 {
		起点, 参数 = 参数[0], 参数[1:]
	}
	if len(参数) != 1 {
		return false
	}
	基准 := 0
	switch 起点 {
	case E文件首:
	case E文件尾:
		基准 = h.长度()
	case E现行位置:
		基准 = h.位置
	default:
		return false
	}
	距离 := 参数[0]
	if 基准 < 0 || 距离 < -基准 || 距离 > math.MaxInt-基准 {
		return false
	}
	h.位置 = 基准 + 距离
	return true
}

// E移到文件首 将读写位置设为 0。文件号无效时返回 false。
func E移到文件首(文件号 int) bool { return E移动读写位置(文件号, E文件首, 0) }

// E移到文件尾 将读写位置移到最后一个字节之后。失败返回 false。
func E移到文件尾(文件号 int) bool { return E移动读写位置(文件号, E文件尾, 0) }

// ReadAt 为分段读取提供不改变位置的视图，只返回首个被其他文件号锁住的字节之前的内容。
func (h *打开项) ReadAt(p []byte, off int64) (int, error) {
	start := int(off)
	if off < 0 || off > math.MaxInt || h.权限&E读入 == 0 {
		return 0, os.ErrPermission
	}
	n := len(p)
	if n > math.MaxInt-start {
		return 0, os.ErrInvalid
	}
	limit := h.可访问末尾(start, start+n)
	if limit == start && n > 0 {
		return 0, os.ErrPermission
	}
	p = p[:limit-start]
	var got int
	var err error
	if h.磁盘 != nil && h.保护 == nil {
		got, err = h.磁盘.ReadAt(p, off)
	} else if start < len(h.原文) {
		got = copy(p, h.原文[start:])
	} else if start < len(h.内存) {
		got = copy(p, h.内存[start:])
	}
	if err == nil && got < n {
		if got == len(p) {
			err = os.ErrPermission
		} else {
			err = io.EOF
		}
	}
	return got, err
}
