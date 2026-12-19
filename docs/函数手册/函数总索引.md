# 公开接口索引

在 Linux amd64 仓库根目录使用 .go-version 指定版本运行 go run ./internal/cmd/index 更新。按包路径与 Go 名称搜索。

## dingding (dingding)

~~~go
type E钉钉机器人 struct{WebHookUrl string; Secret string}
func (*E钉钉机器人).E发送markdown消息(title string, text string, atIdType int, at ...string) error
func (*E钉钉机器人).E发送文本消息(text string, atIdType int, at ...string) error
func New钉钉机器人(WebHookUrl string, secret string) *E钉钉机器人
~~~

## ecache (ecache)

~~~go
type E缓存类 struct{缓存 缓存接口}
func (*E缓存类).Del(key string) error
func (*E缓存类).E删除(key string) error
func (*E缓存类).E取值(key string) interface{}
func (*E缓存类).E设置值(key string, value interface{}, 倒计时秒数 int64) error
func (*E缓存类).Get(key string) interface{}
func (*E缓存类).GetBool(key string) bool
func (*E缓存类).GetBytes(key string) []byte
func (*E缓存类).GetFloat(key string) float64
func (*E缓存类).GetInt(key string) int64
func (*E缓存类).GetString(key string) string
func (*E缓存类).Set(key string, value interface{}, 倒计时秒数 int64) error
type File缓存器 struct{互斥锁 sync.Mutex; 存储路径 string}
func (*File缓存器).Del(key string) error
func (*File缓存器).Get(key string) (interface{}, error)
func (*File缓存器).Set(key string, value interface{}, 倒计时秒数 int64) error
type Mem缓存器 struct{互斥锁 sync.Mutex; 储存容器 map[string]*缓存数据}
func (*Mem缓存器).Del(key string) error
func (*Mem缓存器).Get(key string) (interface{}, error)
func (*Mem缓存器).Set(key string, value interface{}, 倒计时秒数 int64) error
type Mysql缓存器 struct{互斥锁 sync.Mutex; db *gorm.io/gorm.DB}
func (*Mysql缓存器).Del(key string) error
func (*Mysql缓存器).Get(key string) (interface{}, error)
func (*Mysql缓存器).Set(key string, value interface{}, 倒计时秒数 int64) error
func NewFile缓存器(存储路径 string) *File缓存器
func NewMem缓存器() *Mem缓存器
func NewMysql缓存器(数据库连接字符串 string) *Mysql缓存器
func NewRedis缓存器(link string, password string, db int) *Redis缓存器
func NewSqlite缓存器(缓存数据库路径 string) *Sqlite缓存器
func New缓存类(缓存 缓存接口) *E缓存类
type Redis缓存器 struct{互斥锁 sync.Mutex; redis *github.com/gomodule/redigo/redis.Pool}
func (*Redis缓存器).Del(key string) error
func (*Redis缓存器).Get(key string) (interface{}, error)
func (*Redis缓存器).Set(key string, value interface{}, 倒计时秒数 int64) error
type Sqlite缓存器 struct{互斥锁 sync.Mutex; db *gorm.io/gorm.DB}
func (*Sqlite缓存器).Del(key string) error
func (*Sqlite缓存器).Get(key string) (interface{}, error)
func (*Sqlite缓存器).Set(key string, value interface{}, 倒计时秒数 int64) error
~~~

## ecore (ecore)

~~~go
func Base64编码(data []byte) string
func Base64解码(data string) string
func Env(环境变量名称 string, 默认值 string) string
func E二进制(s string) int
func E倒找文本(被搜寻的文本 string, 欲寻找的文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int
func E写到文件(文件名 string, 欲写入文件的数据 []byte) error
func E写环境变量(环境变量名称 string, 欲写入内容 string) bool
func E分割文本(待分割文本 string, 用作分割的文本 string) []string
func E创建目录(欲创建的目录名称 string) error
func E创建目录多级(欲创建的目录名称 string) error
func E删全部空(内容 string) string
func E删尾空(欲删除空格的文本 string) string
func E删除文件(欲删除的文件名 string) error
func E删除目录(欲删除的目录名称 string) error
func E删首尾空(内容 string) string
func E删首空(欲删除空格的文本 string) string
func E判断文本(内容 string, 关键字 ...interface{}) bool
func E判断文本s(内容 string, 关键字 ...interface{}) string
func E判断文本前缀(s string, 前缀 string) bool
func E判断文本后缀(s string, 后缀 string) bool
func E到全角(value string) string
func E到半角(value string) string
func E到大写(value string) string
func E到字节(value interface{}) byte
func E到字节集(value interface{}) []byte
func E到小写(value string) string
func E到数值(value interface{}) float64
func E到整数(value interface{}) int64
func E到文本(value interface{}) string
func E到时间(s string) *E日期时间型
func E到时间从时间戳(s int64) *E日期时间型
func E到结构体(待转换的参数 interface{}, 结构体指针 interface{}) error
func E加载环境变量_从内容到map(s string) (map[string]string, error)
func E加载环境变量_从文件(filepath string) bool
func E十六进制(s string) int
func E取临时文件名(目录名 string) (f *os.File, filepath string, err error)
func E取代码(欲取字符代码的文本 string) int
func E取八进制文本(n int) string
func E取十六进制文本(n int) string
func E取命令行() []string
func E取当前目录() string
func E取拼音(欲取拼音的文本 string, 包含声调 bool, 启用多音字 bool) [][]string
func E取整(value interface{}) int
func E取文件Mime(文件路径 string) string
func E取文件尺寸(文件名 string) int64
func E取文本中间(欲取其部分的文本 string, 起始位置 int64, 欲取出字符的数目 int64) string
func E取文本右边(欲取其部分的文本 string, 欲取出字符的数目 int64) string
func E取文本字数(value string) int
func E取文本左边(欲取其部分的文本 string, 欲取出字符的数目 int64) string
func E取文本长度(value string) int64
func E取时间戳() int64
func E取现行时间() *E日期时间型
func E取空白文本(重复次数 int) string
func E取绝对值(双精度小数型 float64) float64
func E取运行源文件路径() string
func E取运行目录() string
func E取重复文本(重复次数 int, 待重复文本 string) string
func E取随机ip() string
func E取随机数(欲取随机数的最小值 int, 欲取随机数的最大值 int) int
func E取首拼(欲取拼音的文本 string, 启用多音字 bool) [][]string
func E命令行解析()
func E四舍五入(欲被四舍五入的数值 float64, 被舍入的位置 int) float64
func E复制文件(被复制的文件名 string, 复制到的文件名 string) error
func E复制目录(被复制的目录名称 string, 复制到的目录名称 string) error
func E子文本替换(欲被替换的文本 string, 欲被替换的子文本 string, 用作替换的子文本 string, 进行替换的起始位置 int, 替换进行的次数 int, 是否区分大小写 bool) string
func E字符(欲取其字符的字符代码 int8) string
func E寻找文本(被搜寻的文本 string, 欲寻找的文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int
func E延时(欲等待的时间 int64)
type E拼音处理类 struct{}
func (E拼音处理类).E取所有发音(欲取拼音的文本 string, 包含声调 bool) []string
func E文件保存(文件名 string, 欲写入文件的数据 interface{}) error
func E文件写出(文件名 string, 欲写入文件的数据 interface{}) error
func E文件删除(欲删除的文件名 string) bool
func E文件取扩展名(filepath string) string
func E文件取文件名(路径 string, 是否需要后缀 bool) string
func E文件取父目录(dirpath string) string
func E文件是否存在(欲测试的文件名称 string) bool
func E文件更名(欲更名的原文件或目录名 string, 欲更改为的现文件或目录名 string) error
func E文件枚举(欲寻找的目录 string, 欲寻找的文件名 string, files *[]string, 是否带路径 bool, 是否遍历子目录 bool) error
func E文件路径合并处理(elem ...string) string
func E文件追加文本(文件名 string, 欲追加的文本 string) error
func E文本删中间(欲处理文本 string, 起始位置 int64, 删除长度 int64) string
func E文本删右边(欲处理文本 string, 删除长度 int64) string
func E文本删左边(欲处理文本 string, 删除长度 int64) string
func E文本区分_只取字母(s string) string
func E文本区分_只取数字(s string) string
func E文本区分_只取汉子(s string) string
func E文本区分_只取符号(s string) string
func E文本单词首字母大写(s string) string
func E文本取出中间文本(内容 string, 左边文本 string, 右边文本 string) string
func E文本取出文本中汉字(s string) string
func E文本取右边(被查找的文本 string, 欲寻找的文本 string) string
func E文本取左边(被查找的文本 string, 欲寻找的文本 string) string
func E文本取随机姓氏() string
func E文本取随机字母(要取的字符数 int, 字母类型 int) string
func E文本取随机字母和数字(要取的字符数 int) string
func E文本取随机数字(要取的字符数 int) string
func E文本句子首字母大写(s string) string
func E文本搜索切片文本(a []string, s string) int
func E文本是否为大写字母(s string) bool
func E文本是否为字母(s string) bool
func E文本是否为小写字母(s string) bool
func E文本是否为数字(s string) bool
func E文本是否为汉字(s string) bool
func E文本替换(欲被替换的文本 string, 起始替换位置 int, 替换长度 int, 用作替换的文本 string) string
func E文本相似文本(first string, second string, percent *float64) int
func E文本编码转换(str interface{}, 来源编码 string, 目标编码 string) string
func E文本自动换行(s string, 每行几个字符 int, 分隔符 string) string
func E文本自动补零(s string, len int) string
func E文本逐字分割(s string) []string
func E文本随机文本(s string) string
func E文本颠倒(s string) string
func E文本首字母改大写(s string) string
type E日期时间型 struct{Time *github.com/gogf/gf/v2/os/gtime.Time}
func (*E日期时间型).E到友好时间() string
func (*E日期时间型).E取分钟() int64
func (*E日期时间型).E取小时() int64
func (*E日期时间型).E取年份() int64
func (*E日期时间型).E取微秒() int64
func (*E日期时间型).E取日() int64
func (*E日期时间型).E取时间戳() int64
func (*E日期时间型).E取时间戳微秒() int64
func (*E日期时间型).E取时间戳毫秒() int64
func (*E日期时间型).E取时间戳纳秒() int64
func (*E日期时间型).E取星期几() int64
func (*E日期时间型).E取月份() int64
func (*E日期时间型).E取月天数() int64
func (*E日期时间型).E取毫秒() int64
func (*E日期时间型).E取秒() int64
func (*E日期时间型).E取纳秒() int64
func (*E日期时间型).E增减日期(年 int, 月 int, 日 int) *E日期时间型
func (*E日期时间型).E增减时间(时 int, 分 int, 秒 int) *E日期时间型
func (*E日期时间型).E大于(time *E日期时间型) bool
func (*E日期时间型).E小于(time *E日期时间型) bool
func (*E日期时间型).E时间到文本(format string) string
func (*E日期时间型).E等于(time *E日期时间型) bool
type E时钟 struct{}
func (*E时钟).E创建(fn func() bool, 时钟周期 int64)
func (*E时钟).E创建执行一次(fn func(), 时钟周期 int64)
func (*E时钟).E时钟周期函数(fn func(), 时钟周期 int64) func()
func E时钟_创建(fn func() bool, 时钟周期 int64)
func E时钟_创建周期函数(fn func(), 时钟周期 int64) func()
func E时钟_创建执行一次(fn func(), 时钟周期 int64)
type E时间统计类 struct{t time.Time}
func (*E时间统计类).E取毫秒() string
func (*E时间统计类).E取秒() string
func (*E时间统计类).E开始()
func E标准输入() string
func E标准输出(欲写入的数据 ...interface{})
func E格式化文本(format string, a ...interface{}) string
type E正则表达式 struct{r *regexp.Regexp; res [][]string; Count int; SubmatchCount2 int; 正则表达式文本 string; 被搜索的文本 string}
func (*E正则表达式).E创建(正则表达式文本 string, 被搜索的文本 string) bool
func (*E正则表达式).E取匹配数量() int
func (*E正则表达式).E取匹配文本(匹配索引 int) string
func (*E正则表达式).E取子匹配数量() int
func (*E正则表达式).E取子匹配文本(匹配索引 int, 子表达式索引 int) string
func (*E正则表达式).E替换(用作替换的文本 string) string
func (*E正则表达式).GetResult() [][]string
func E求余弦(欲进行计算的角 float64) float64
func E求反正切(欲求其反正切值的数值 float64) float64
func E求平方根(欲求平方根的数值 float64) float64
func E求次方(欲求次方数值 float64, 次方数 float64) float64
func E求正切(欲进行计算的角 float64) float64
func E求正弦(欲进行计算的角 float64) float64
func E目录枚举子目录(父文件夹路径 string, 子目录数组 *[]string, 是否带路径 bool, 是否继续向下枚举 bool) error
func E移动文件(被移动的文件 string, 移动到的位置 string) error
func E结束()
func E编码_gbk到utf8(str string) string
func E编码_utf8到gbk(str string) string
func E编码_是否为gbk(data []byte) bool
func E编码_是否为utf8(data []byte) bool
func E编码_检测(s interface{}) string
func E置当前目录(目录 string) error
func E置随机数种子(欲置入的种子数值 int64)
func E计算数学表达式(v string) string
func E设置命令行(name string, defaultvalue string, help string, value *string)
func E读入文件(文件名 string) []byte
func E读入文本(文件名 string) string
func E读环境变量(环境变量名称 string, 默认值 ...interface{}) string
func E调试输出(a ...interface{})
func E调试输出格式化(s string, a ...interface{})
func E路径取基本部分(路径 string) string
func E路径取扩展名(路径 string) string
func E路径取目录(路径 string) string
func E路径合并(elem ...string) string
func E路径是否为绝对路径(路径 string) bool
func E路径是否匹配(模式 string, 名称 string) (bool, error)
func E路径清理(路径 string) string
func E路径连接(元素 ...string) string
func E运行_mac(欲运行的命令行 string, 是否等待程序运行完毕 bool, fc interface{}) string
func E运行_win(欲运行的命令行 string, 是否等待程序运行完毕 bool) string
func GetModuleName() string
func NewStrArray(safe ...bool) *StrArray
func NewStrArrayFrom(Array []string, safe ...bool) *StrArray
func NewStrArrayFromCopy(Array []string, safe ...bool) *StrArray
func NewStrArraySize(size int, cap int, safe ...bool) *StrArray
func New文本型数组() *StrArray
func New日期时间型() *E日期时间型
func New时钟() *E时钟
func New时间统计类() *E时间统计类
func New正则表达式(正则表达式文本 string, 被搜索的文本 string) (*E正则表达式, bool)
type StrArray struct{mu *github.com/duolabmeng6/goefun/v2/src/rwmutex.RWMutex; Array []string}
func (*StrArray).Append(value ...string) *StrArray
func (*StrArray).Chunk(size int) [][]string
func (*StrArray).Clear() *StrArray
func (*StrArray).Clone() (newArray *StrArray)
func (*StrArray).Contains(value string) bool
func (*StrArray).CountValues() map[string]int
func (*StrArray).E删除成员(欲删除的位置 int)
func (*StrArray).E加入成员(s string)
func (*StrArray).E取值(i int) string
func (*StrArray).E取数组成员数() int
func (*StrArray).E插入成员(欲插入的位置 int, 欲插入的成员数据 string)
func (*StrArray).E数组排序(排序方向是否为从小到大 bool)
func (*StrArray).E清除数组()
func (*StrArray).Fill(startIndex int, num int, value string) *StrArray
func (*StrArray).Get(index int) string
func (*StrArray).InsertAfter(index int, value string) *StrArray
func (*StrArray).InsertBefore(index int, value string) *StrArray
func (*StrArray).Interfaces() []interface{}
func (*StrArray).Iterator(f func(k int, v string) bool)
func (*StrArray).IteratorAsc(f func(k int, v string) bool)
func (*StrArray).IteratorDesc(f func(k int, v string) bool)
func (*StrArray).Join(glue string) string
func (*StrArray).Len() int
func (*StrArray).LockFunc(f func(Array []string)) *StrArray
func (*StrArray).MarshalJSON() ([]byte, error)
func (*StrArray).Pad(size int, value string) *StrArray
func (*StrArray).PopLeft() string
func (*StrArray).PopLefts(size int) []string
func (*StrArray).PopRand() string
func (*StrArray).PopRands(size int) []string
func (*StrArray).PopRight() string
func (*StrArray).PopRights(size int) []string
func (*StrArray).PushLeft(value ...string) *StrArray
func (*StrArray).PushRight(value ...string) *StrArray
func (*StrArray).RLockFunc(f func(Array []string)) *StrArray
func (*StrArray).Rand() string
func (*StrArray).Rands(size int) []string
func (*StrArray).Range(start int, end ...int) []string
func (*StrArray).Remove(index int) string
func (*StrArray).RemoveValue(value string) bool
func (*StrArray).Replace(Array []string) *StrArray
func (*StrArray).Reverse() *StrArray
func (*StrArray).Search(value string) int
func (*StrArray).Set(index int, value string) *StrArray
func (*StrArray).SetArray(Array []string) *StrArray
func (*StrArray).Shuffle() *StrArray
func (*StrArray).Slice() []string
func (*StrArray).Sort(reverse ...bool) *StrArray
func (*StrArray).SortFunc(less func(v1 string, v2 string) bool) *StrArray
func (*StrArray).String() string
func (*StrArray).SubSlice(offset int, length ...int) []string
func (*StrArray).Sum() (sum int)
func (*StrArray).Unique() *StrArray
func (*StrArray).UnmarshalJSON(b []byte) error
func (*StrArray).UnmarshalValue(value interface{}) error
func StrCut(内容 string, 表达式 string) string
func URL编码(str string) string
func URL解析(str string, component int) map[string]string
func URL解码(str string) string
~~~

## edb (edb)

~~~go
type DatabaseOperator interface{BeginTransaction() error; CommitTransaction() error; Connect(string) error; Count(string, map[string]interface{}) (int64, error); Delete(string, map[string]interface{}) (int64, error); Insert(string, map[string]interface{}) (int64, error); Query(string) ([]map[string]interface{}, error); QueryWithPagination(string, int, int) ([]map[string]interface{}, error); RollbackTransaction() error; Update(string, map[string]interface{}) (int64, error)}
type H map[string]any
func LIMIT(Page interface{}, PerPage interface{}) string
type MySQLQueryBuilder struct{db *Mysql数据库操作类; selectCols []string; fromTable string; whereConds []string; whereArgs []interface{}; orWhereConds []string; orWhereArgs []interface{}; orderCols []string; limit []int64; isDeleteQuery bool}
func (*MySQLQueryBuilder).Count() (int64, error)
func (*MySQLQueryBuilder).Delete() (int64, error)
func (*MySQLQueryBuilder).First() (map[string]interface{}, error)
func (*MySQLQueryBuilder).From(table string) *MySQLQueryBuilder
func (*MySQLQueryBuilder).Get() ([]map[string]interface{}, error)
func (*MySQLQueryBuilder).GetInt() (int64, error)
func (*MySQLQueryBuilder).Insert(data map[string]interface{}) (int64, error)
func (*MySQLQueryBuilder).Limit(offset int64, limit int64) *MySQLQueryBuilder
func (*MySQLQueryBuilder).OrWhere(column string, operator string, value interface{}) *MySQLQueryBuilder
func (*MySQLQueryBuilder).OrderBy(cols ...string) *MySQLQueryBuilder
func (*MySQLQueryBuilder).Paginate(total int64, current_pages int64) *MySQLQueryBuilder
func (*MySQLQueryBuilder).Select(cols ...string) *MySQLQueryBuilder
func (*MySQLQueryBuilder).ToSQL() (string, []interface{})
func (*MySQLQueryBuilder).Update(data map[string]interface{}) (int64, error)
func (*MySQLQueryBuilder).Where(column string, operator string, value interface{}) *MySQLQueryBuilder
type Mysql数据库操作类 struct{db *github.com/jmoiron/sqlx.DB; tx *github.com/jmoiron/sqlx.Tx; dbName string}
func (*Mysql数据库操作类).BeginTransaction() error
func (*Mysql数据库操作类).CommitTransaction() error
func (*Mysql数据库操作类).Connect(datasourceName string) error
func (*Mysql数据库操作类).Count(queryStr string, args map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).CountRaw(queryStr string, args []interface{}) (int64, error)
func (*Mysql数据库操作类).Delete(queryStr string, args map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).ExecRaw(queryStr string, args []interface{}) (int64, error)
func (*Mysql数据库操作类).E关闭数据库()
func (*Mysql数据库操作类).E删除(删除语句 string, 参数 map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).E回滚事务() error
func (*Mysql数据库操作类).E开始事务() error
func (*Mysql数据库操作类).E提交事务() error
func (*Mysql数据库操作类).E插入(插入语句 string, 参数 map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).E更新(更新语句 string, 参数 map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).E查询(查询语句 string, 参数 map[string]interface{}) ([]map[string]interface{}, error)
func (*Mysql数据库操作类).E连接数据库(数据库连接信息 string) error
func (*Mysql数据库操作类).GetAllTableName() ([]string, error)
func (*Mysql数据库操作类).GetTableInfo(table string) (*github.com/elliotchance/orderedmap/v2.OrderedMap[string, map[string]interface{}], error)
func (*Mysql数据库操作类).Insert(queryStr string, args map[string]interface{}) (int64, error)
func (*Mysql数据库操作类).Query(queryStr string, args map[string]interface{}) ([]map[string]interface{}, error)
func (*Mysql数据库操作类).QueryRaw(queryStr string, args []interface{}) ([]map[string]interface{}, error)
func (*Mysql数据库操作类).RollbackTransaction() error
func (*Mysql数据库操作类).Update(queryStr string, args map[string]interface{}) (int64, error)
func NewMySQLQueryBuilder() *MySQLQueryBuilder
func NewMySQL查询构建器(db *Mysql数据库操作类) *MySQLQueryBuilder
func NewMysql数据库操作类() *Mysql数据库操作类
func OrderBY(参数 ...interface{}) string
~~~

## efile (efile)

~~~go
func New七牛KODO储存器(七牛KODO储存器配置 七牛KODO储存器配置) *七牛KODO储存器
func New文件储存类(默认储存器 string) *文件储存类
func New本地文件储存器(存储路径 string) *本地文件储存器
func New阿里云OSS储存器(阿里云OSS储存器配置 阿里云OSS储存器配置) *阿里云OSS储存器
~~~

## egin (egin)

~~~go
func AutoVerifyHandler(handlerFunc interface{}) func(*github.com/gin-gonic/gin.Context)
func CopyStruct(src interface{}, dst interface{}) error
func E加载html模板路径(r *github.com/gin-gonic/gin.Engine, 模板路径 string)
func E绑定静态文件目录(r *github.com/gin-gonic/gin.Engine, 静态目录路径 string)
func E获取多个文件(c *github.com/gin-gonic/gin.Context, 表单名称 string, 上传路径 string) ([]string, []error)
func E获取文件(c *github.com/gin-gonic/gin.Context, 表单名称 string, 上传路径 string) (string, error)
func I(c *github.com/gin-gonic/gin.Context, 规则 string, 默认值 string) string
func IAll(c *github.com/gin-gonic/gin.Context) map[string]interface{}
func IVerify(c *github.com/gin-gonic/gin.Context, 规则 string, 默认值 string, 验证规则 string, 验证规则消息 string) (string, error)
func ItoInt64(c *github.com/gin-gonic/gin.Context, 规则 string, 默认值 string) int64
func NewError(code int, msg string) error
func Verify(c *github.com/gin-gonic/gin.Context, dst interface{}) error
~~~

## egin/Middleware (Middleware)

~~~go
func BasicAuthMiddleware(realm string, username string, password string) github.com/gin-gonic/gin.HandlerFunc
func CrossMiddleware() github.com/gin-gonic/gin.HandlerFunc
func JsonFormatMiddleware(CamelCase bool, UrlPrefix string) github.com/gin-gonic/gin.HandlerFunc
func JwtVerifyMiddleware(RedirectUrl string) github.com/gin-gonic/gin.HandlerFunc
func LoggerMiddleware() github.com/gin-gonic/gin.HandlerFunc
type ResponseWriterWrapper struct{github.com/gin-gonic/gin.ResponseWriter; Body *bytes.Buffer; CamelCase bool}
func (ResponseWriterWrapper).Write(b []byte) (int, error)
func (ResponseWriterWrapper).WriteString(s string) (int, error)
~~~

## egin/errorx (errorx)

~~~go
type CodeError struct{Code int "json:\"code\""; Msg string "json:\"msg\""}
func (*CodeError).Data() *CodeErrorResponse
func (*CodeError).Error() string
type CodeErrorResponse struct{Code int "json:\"code\""; Msg string "json:\"msg\""}
func NewCodeError(code int, msg string) error
func NewDefaultError(msg string) error
~~~

## egin/jsonconv (jsonconv)

~~~go
type Buffer struct{*bytes.Buffer}
func (*Buffer).Append(i interface{}) *Buffer
func Camel2Case(name string) string
func Case2Camel(name string) string
type JsonCamelCase struct{Value interface{}}
func (JsonCamelCase).MarshalJSON() ([]byte, error)
type JsonSnakeCase struct{Value interface{}}
func (JsonSnakeCase).MarshalJSON() ([]byte, error)
func Lcfirst(str string) string
func NewBuffer() *Buffer
func Ucfirst(str string) string
~~~

## egin/jwt (jwt)

~~~go
type AuthClaim struct{Uid int64 "json:\"uid\""; github.com/golang-jwt/jwt/v4.RegisteredClaims}
func GenerateToken(uid int64) (tokenStr string)
func ParseToken(tokenString string) (auth AuthClaim, Valid bool)
const TokenExpireDuration time.Duration
~~~

## egin/logger (logger)

~~~go
func E初始化Gin日志类(日志文件路径 string, 日志级别 string)
func GinLogger() github.com/gin-gonic/gin.HandlerFunc
func GinRecovery(stack bool) github.com/gin-gonic/gin.HandlerFunc
~~~

## ehttp (ehttp)

~~~go
type Ehttp struct{client *net/http.Client; transport *net/http.Transport; Headers net/http.Header; Timeout int; Response *net/http.Response; Cookies *github.com/duolabmeng6/goefun/v2/src/cookiejar.Jar; 状态码 int; cookieFilePath string; E重定向方式 int; Location string; E代理方式 int; Proxy string; ProxyAuth string; 全局头信息 string; 默认头信息 string; TimeOut int}
func (*Ehttp).E取伪造代理ip头信息() string
func (*Ehttp).E取头信息(s string) string
func (*Ehttp).E取所有头信息() string
func (*Ehttp).E取状态码() int
func (*Ehttp).E设置全局HTTP代理(proxy string, proxyAuth string) *Ehttp
func (*Ehttp).E设置全局头信息(s interface{}) *Ehttp
func (*Ehttp).E设置本次不使用代理() *Ehttp
func (*Ehttp).E设置自动管理cookie(cookie文件路径 string) *Ehttp
func (*Ehttp).E设置超时时间(超时时间 int) *Ehttp
func (*Ehttp).E访问(url string, 访问方法 string, 发送文本 string, 附加头信息 string) ([]byte, error)
func (*Ehttp).E访问失败() bool
func (*Ehttp).Get(url string, v ...interface{}) (string, error)
func (*Ehttp).GetByte(url string, v ...interface{}) ([]byte, error)
func (*Ehttp).GetLcation() string
func (*Ehttp).Post(url string, s interface{}, headers ...interface{}) (string, error)
func (*Ehttp).PostByte(url string, s interface{}, headers ...interface{}) ([]byte, error)
func (*Ehttp).PostFile(url string, s interface{}, headers ...interface{}) ([]byte, error)
func (*Ehttp).SetAutoSaveCookie(filepath string) *Ehttp
func (*Ehttp).SetGlobalHeaders(str string) *Ehttp
func (*Ehttp).SetProxy(proxy string, proxyAuth string) *Ehttp
func (*Ehttp).SetTimeOut(超时时间 int) *Ehttp
func NewHttp() *Ehttp
~~~

## ejs (ejs)

~~~go
func RunJs(content string, functionName string, args ...interface{}) string
~~~

## elog (elog)

~~~go
type E日志类 struct{Logger *go.uber.org/zap.SugaredLogger; LoggerObj *go.uber.org/zap.Logger}
func (*E日志类).E信息日志(msg string, keysAndValues ...interface{})
func (*E日志类).E初始化(日志文件路径 string, 日志级别 string) *E日志类
func (*E日志类).E警告日志(msg string, keysAndValues ...interface{})
func (*E日志类).E错误日志(msg string, keysAndValues ...interface{})
func (*E日志类).Log(msg string, keysAndValues ...interface{})
func New日志类(日志文件路径 string, 日志级别 string) *E日志类
~~~

## encrypt (encrypt)

~~~go
func AesCFB加密(plainText []byte, key []byte, padding *int, iv ...[]byte) ([]byte, error)
func AesCFB解密(cipherText []byte, key []byte, unPadding int, iv ...[]byte) ([]byte, error)
func Aes加密(plainText []byte, key []byte, iv ...[]byte) ([]byte, error)
func Aes解密(cipherText []byte, key []byte, iv ...[]byte) ([]byte, error)
func Crc32加密(v interface{}) uint32
func DesECB加密(plainText []byte, key []byte, padding int) ([]byte, error)
func DesECB解密(cipherText []byte, key []byte, padding int) ([]byte, error)
func Md5加密(data interface{}) (encrypt string, err error)
func Md5加密从文件(path string) (encrypt string, err error)
func Sha1加密(v interface{}) string
func Sha1加密从文件(path string) (encrypt string, err error)
~~~

## etext (etext)

~~~go
func E倒找文本(文本 string, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int
func E取文本中间(文本 string, 起始位置 int64, 数目 int64) string
func E取文本右边(文本 string, 数目 int64) string
func E取文本左边(文本 string, 数目 int64) string
func E取文本长度(文本 string) int64
func E寻找文本(文本 string, 子文本 string, 起始搜寻位置 int, 是否不区分大小写 bool) int
~~~

## etool (etool)

~~~go
type EJson struct{Json *github.com/duolabmeng6/goefun/v2/src/gabs.Container}
func (*EJson).Clear() *EJson
func (*EJson).Data() interface{}
func (*EJson).Del(key string) error
func (*EJson).E删除(key string) error
func (*EJson).E到JSON(是否修饰 bool) string
func (*EJson).E取值(key string) int64
func (*EJson).E取文本(key string) string
func (*EJson).E取逻辑值(key string) bool
func (*EJson).GetArrayAllData(s string) []*github.com/duolabmeng6/goefun/v2/src/gabs.Container
func (*EJson).GetArrayCount(s string) int
func (*EJson).GetBool(key string) bool
func (*EJson).GetInt(key string) int64
func (*EJson).GetString(key string) string
func (*EJson).Init() *EJson
func (*EJson).LoadFromJsonFile(filepath string) bool
func (*EJson).LoadFromJsonString(data string) bool
func (*EJson).Set(key string, value interface{})
func (*EJson).SetArray(key string, value interface{})
func (*EJson).ToJson(是否修饰 bool) string
func E取UUID() string
func E取md5(data []byte) string
func E取md5从文本(str string) string
func E取数据摘要(data []byte) string
func E取短Id() string
type E存取队列 struct{queue *github.com/gogf/gf/v2/container/gqueue.Queue}
func (*E存取队列).E初始化()
func (*E存取队列).E压入队列(v interface{})
func (*E存取队列).E压入顶部(v interface{})
func (*E存取队列).E取数量() int64
func (*E存取队列).E弹出尾部() interface{}
func (*E存取队列).E弹出队列() interface{}
func (*E存取队列).E清空()
func E获取ip信息(ip string) string
func E获取本机ip() string
type H map[string]interface{}
func NewJson() *EJson
func New存取键值表() *EJson
func New存取队列() *E存取队列
~~~

## etranslation (etranslation)

~~~go
type DeepL免费翻译 struct{E语言转转换键值 map[string]string}
func (*DeepL免费翻译).E取初始化参数() []string
func (*DeepL免费翻译).E翻译(text string, from string, to string) (string, error)
type DeepL翻译 struct{E语言转转换键值 map[string]string; AuthKey string}
func (*DeepL翻译).E取初始化参数() []string
func (*DeepL翻译).E翻译(text string, from string, to string) (string, error)
func E内容语言类型检测(text string) string
func E简写转中文(abbreviation string) string
type E翻译 struct{服务 map[string]翻译模块}
func (*E翻译).E列出翻译模块() []string
func (*E翻译).E列出翻译模块和初始化参数() []翻译模块初始化参数
func (*E翻译).E取翻译模块(name string) 翻译模块
func (*E翻译).E模块是否存在(name string) bool
func (*E翻译).E注册服务(name string, service 翻译模块)
type E语言列表数据 struct{Name string "json:\"name\""; Value string "json:\"value\""}
type E语言列表结构 struct{ChineseName string "json:\"chineseName\""; EnglishName string "json:\"englishName\""; LocalName string "json:\"localName\""; FlagEmoji string "json:\"flagEmoji\""; LocaleIdentifier string "json:\"localeIdentifier\""; VoiceName string "json:\"voiceName\""}
type G语言列表 struct{E语言数组 []E语言列表结构}
func (*G语言列表).E从区域标识取接口标识(区域标识符 string, 转换结构体 map[string]string) string
func (*G语言列表).E取全部名称对照数组() []E语言列表数据
func (*G语言列表).E获取全部语言() []E语言列表结构
func NewDeepL免费翻译() *DeepL免费翻译
func NewDeepL翻译(AuthKey string) *DeepL翻译
func NewOpenAI翻译(prompt string, key string) *OpenAI翻译
func New彩云小译(token string) *彩云小译
func New必应免费翻译() *必应免费翻译
func New搜狗免费翻译() *搜狗免费翻译
func New有道翻译(appID string, key string) *有道翻译
func New火山翻译(appID string, key string) *火山翻译
func New爱词霸免费翻译() *爱词霸免费翻译
func New百度翻译(appID string, key string) *百度翻译
func New系统翻译() *系统翻译
func New翻译() *E翻译
func New腾讯翻译(appID string, key string) *腾讯翻译
func New语言列表() *G语言列表
func New阿里云免费翻译() *阿里云免费翻译
func New阿里云翻译(appID string, key string) *阿里云翻译
type OpenAI翻译 struct{Key string; Prompt string; E语言转转换键值 map[string]string}
func (*OpenAI翻译).E取初始化参数() []string
func (*OpenAI翻译).E翻译(text string, from string, to string) (string, error)
~~~

## model/eDingtalkBot (eDingtalkBot)

~~~go
type EDingtalkBot struct{clientId string; clientSecret string; voiceMode bool}
func (*EDingtalkBot).E创建机器人(clientId string, clientSecret string, onChatBotMessageReceived func(ctx context.Context, data *github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot.BotCallbackDataModel) ([]byte, error)) error
type EDingtalkBotI interface{E创建机器人(clientId string, clientSecret string, onChatBotMessageReceived func(ctx context.Context, data *github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot.BotCallbackDataModel) ([]byte, error)) error}
func E钉钉上传文件(token string, path string) (string, error)
func E钉钉取Token(appkey string, appsecret string) string
func NewEDingtalkBot() *EDingtalkBot
~~~

## model/eThreadPool (eThreadPool)

~~~go
type E线程池 struct{swg github.com/duolabmeng6/goefun/v2/src/sizedwaitgroup.SizedWaitGroup}
func (*E线程池).E初始化(最大任务数量 int)
func (*E线程池).E加入任务()
func (*E线程池).E完成()
func (*E线程池).E等待任务完成()
type E读写共享锁 struct{lock sync.RWMutex}
func (*E读写共享锁).E开始写()
func (*E读写共享锁).E开始读()
func (*E读写共享锁).E结束写()
func (*E读写共享锁).E结束读()
func New线程池(最大任务数量 int) *E线程池
func New读写共享锁() *E读写共享锁
~~~

## model/ebarcode (ebarcode)

~~~go
func E保存条码到文件(条码对象 github.com/boombuler/barcode.Barcode, 文件名 string) error
type E条码 struct{E条码 github.com/boombuler/barcode.Barcode}
func (*E条码).E保存文件(文件名 string) error
func (*E条码).E到字节数组() ([]byte, error)
func (*E条码).E取元数据() github.com/boombuler/barcode.Metadata
func (*E条码).E取内容() string
func (*E条码).E置尺寸(宽度 int, 高度 int) (github.com/boombuler/barcode.Barcode, error)
type E条码接口 interface{E保存文件(文件名 string) error; E到字节数组() ([]byte, error); E取元数据() github.com/boombuler/barcode.Metadata; E取内容() string; E置尺寸(宽度 int, 高度 int) (github.com/boombuler/barcode.Barcode, error)}
func E生成Codabar(条码内容 string) (github.com/boombuler/barcode.Barcode, error)
func E生成Code128(条码内容 string) (github.com/boombuler/barcode.Barcode, error)
func E生成Code128无校验(条码内容 string) (github.com/boombuler/barcode.Barcode, error)
func E生成Code39(条码内容 string, 包含校验和 bool, ASCII模式 bool) (github.com/boombuler/barcode.Barcode, error)
func E生成Code93(条码内容 string, 包含校验和 bool, ASCII模式 bool) (github.com/boombuler/barcode.Barcode, error)
func E生成EAN(条码内容 string) (github.com/boombuler/barcode.Barcode, error)
func E生成PDF417(条码内容 string, 纠错级别 byte) (github.com/boombuler/barcode.Barcode, error)
func E生成二五条码(条码内容 string, 启用交错编码 bool) (github.com/boombuler/barcode.Barcode, error)
func E生成二维条码(欲生成的数据 []byte, 最小错误 int, 层数 int) (github.com/boombuler/barcode.Barcode, error)
func E生成矩阵条码(条码内容 string) (github.com/boombuler/barcode.Barcode, error)
~~~

## model/egzip (egzip)

~~~go
func Gzip压缩数据(data []byte, level ...int) ([]byte, error)
func Gzip解压数据(data []byte) ([]byte, error)
~~~

## model/eini (eini)

~~~go
type E配置项 struct{cfg *gopkg.in/ini.v1.File; 节名区分大小写 bool}
func (*E配置项).E写到文件(fileapth string)
func (*E配置项).E写配置项(节名称 string, 配置项名称 string, 设置文本 string) bool
func (*E配置项).E加载配置项从内存(v string) bool
func (*E配置项).E加载配置项从文件(fileapth string) bool
func (*E配置项).E取节名() []string
func (*E配置项).E取项名(节名称 string) []string
func (*E配置项).E设置节名不区分大小写()
func (*E配置项).E读配置项(节名称 string, 配置项名称 string, 默认文本 string) string
func New配置项(配置项数据 string, 是否区分大小写 bool) *E配置项
~~~

## model/ejson (ejson)

~~~go
type EJson struct{EJsonI; data map[string]interface{}}
func (*EJson).E加载(字符串 string) error
func (*EJson).E加载从env配置内容(env内容 string) error
func (*EJson).E加载从ini配置内容(INI字符串 string) error
func (*EJson).E加载从toml配置内容(toml内容 string) error
func (*EJson).E加载从yaml配置内容(yaml内容 string) error
func (*EJson).E取值(pathKey string) (any, error)
func (*EJson).E导出为JSON() (string, error)
func (*EJson).E置值(pathKey string, value any) error
type EJsonI interface{E加载(字符串 string) error; E加载从env配置内容(字符串 string) error; E加载从ini配置内容(字符串 string) error; E加载从toml配置内容(字符串 string) error; E加载从yaml配置内容(字符串 string) error; E取值(pathKey string) (any, error); E导出为JSON() (string, error); E置值(pathKey string, value any) error}
func E到Json(v interface{}) string
func Json美化(v interface{}) string
func Json解析(data string, path string) github.com/tidwall/gjson.Result
func Json解析文本(data string, path string) string
func NewEJson() *EJson
~~~

## model/esqlite (esqlite)

~~~go
type ESqlite struct{ESqliteI; db *gorm.io/gorm.DB}
func (*ESqlite).E关闭数据库() error
func (*ESqlite).E打开内存数据库() error
func (*ESqlite).E打开数据库(数据库文件 string) error
func (*ESqlite).E执行SQL(命令 string) error
func (*ESqlite).E执行事务(f func(tx *gorm.io/gorm.DB) error) error
func (*ESqlite).E执行查询SQL(命令 string) ([]map[string]interface{}, error)
type ESqliteI interface{E关闭数据库() error; E打开内存数据库() error; E打开数据库(数据库文件 string) error; E执行SQL(命令 string) error; E执行事务(f func(tx *gorm.io/gorm.DB) error) error; E执行查询SQL(命令 string) ([]map[string]interface{}, error)}
func NewESqlite() *ESqlite
~~~

## model/essh (ssh)

~~~go
type ESSH struct{ESSHI; client *golang.org/x/crypto/ssh.Client; sftpClient *github.com/pkg/sftp.Client}
func (*ESSH).E上传文件(本地文件 string, 远程文件 string, fn func(进度 int)) error
func (*ESSH).E下载文件(远程文件 string, 本地文件 string, fn func(进度 int)) error
func (*ESSH).E关闭() error
func (*ESSH).E取文件列表(远程文件夹 string) ([]string, error)
func (*ESSH).E执行命令(命令 string) (string, error)
func (*ESSH).E执行命令2(命令 string, fn func(回调信息 string) bool) error
func (*ESSH).E连接服务器(服务器IP地址 string, 端口 int, 用户名 string, 密码 string) error
type ESSHI interface{E上传文件(本地文件 string, 远程文件 string, fn func(进度 int)) error; E下载文件(远程文件 string, 本地文件 string, fn func(进度 int)) error; E关闭() error; E取文件列表(远程文件夹 string) ([]string, error); E执行命令(命令 string) (string, error); E执行命令2(命令 string, fn func(回调信息 string) bool) error; E连接服务器(服务器IP地址 string, 端口 int, 用户名 string, 密码 string) error}
func NewESSH() *ESSH
~~~

## model/etts (etts)

~~~go
type ETTS struct{ETTSI; TTS *github.com/longbai/edgetts.EdgeTTS; displayShortMap map[string]string; E当前音色 string; E存放目录 string}
func (*ETTS).E创建() error
func (*ETTS).E文本转语音(文本 string) (string, error)
func (*ETTS).E设置音色(人名 string)
type ETTSI interface{E创建() *ETTS; E文本转语音(文本 string) error; E设置音色(人名 string)}
func E取MP3时间(文件路径 string) (int, error)
func NewETTS(E存放目录 string) *ETTS
~~~

## model/eval (eval)

~~~go
func E到Json(v interface{}) string
func E到Json美化(v interface{}) string
func E到字节(value interface{}) byte
func E到字节集(value interface{}) []byte
func E到数值(value interface{}) float64
func E到整数(value interface{}) int
func E到整数64位(value interface{}) int64
func E到文本(value interface{}) string
~~~

## model/ezip (ezip)

~~~go
func Zip压缩到io(压缩包路径 string, writer io.Writer, 路径前缀 ...string) error
func Zip压缩到文件(压缩包路径 string, 目标目录 string, 路径前缀 ...string) error
func Zip解压从数据(data []byte, 目标目录 string, 路径前缀 ...string) error
func Zip解压从文件(压缩包路径 string, 目标目录 string, 路径前缀 ...string) error
~~~

## model/ezlib (ezlib)

~~~go
func Zlib压缩数据(data []byte) ([]byte, error)
func Zlib解压数据(data []byte) ([]byte, error)
~~~

## model/idgenerator (idgenerator)

~~~go
const Base2 EID编码格式
const Base32 EID编码格式
const Base36 EID编码格式
const Base58 EID编码格式
const Base64 EID编码格式
func EID到文本(ID值 int64, 编码格式 EID编码格式) string
type EID编码格式 int
func E创建(结点ID int64) (*E雪花算法类, error)
const E文本 EID编码格式
func E文本到ID(ID文本 string, 编码格式 EID编码格式) (int64, error)
type E雪花算法类 struct{node *github.com/bwmarrin/snowflake.Node}
func (*E雪花算法类).E取ID() int64
~~~

## model/qrcodeTool (qrcodeTool)

~~~go
const E中级 E二维码纠错级别
type E二维码工具类 struct{}
func (E二维码工具类).E生成二维码(二维码内容 string, 尺寸 int, 纠错级别 E二维码纠错级别) ([]byte, error)
func (E二维码工具类).E生成并保存(二维码内容 string, 尺寸 int, 保存文件名 string, 纠错级别 E二维码纠错级别) error
func (E二维码工具类).E生成并保存2(二维码内容 string, 尺寸 int, 保存文件名 string, 背景颜色 image/color.Color, 前景颜色 image/color.Color, 纠错级别 E二维码纠错级别) error
func (E二维码工具类).E识别二维码(file *os.File) (string, error)
type E二维码类 struct{E内容 string; E纠错级别 E二维码纠错级别; E前景颜色 image/color.Color; E背景颜色 image/color.Color; E禁用边框 bool; qrCode *github.com/skip2/go-qrcode.QRCode}
func (*E二维码类).E写出文件(尺寸 int, 文件名 string) error
func (*E二维码类).E写到接口(尺寸 int, w *os.File) error
func (*E二维码类).E取图像文本(反向颜色 bool) string
func (*E二维码类).E取坐标数组() [][]bool
func (*E二维码类).E取小图像文本(反向颜色 bool) string
func (*E二维码类).E生成二维码(尺寸 int) []byte
func (E二维码类).E创建(二维码内容 string, 级别 E二维码纠错级别) (*E二维码类, error)
func (E二维码类).E创建2(二维码内容 string, 版本号 int, 级别 E二维码纠错级别) (*E二维码类, error)
type E二维码纠错级别 = github.com/skip2/go-qrcode.RecoveryLevel
const E低级 E二维码纠错级别
const E最高级 E二维码纠错级别
const E高级 E二维码纠错级别
~~~

## model/useragentparser (useragentparser)

~~~go
const EEdge浏览器 untyped string
const EIE浏览器 untyped string
const EIOS系统 untyped string
const ELinux系统 untyped string
const EMacOS系统 untyped string
const EOperaMini浏览器 untyped string
const EOpera浏览器 untyped string
const ESafari浏览器 untyped string
const EWindows系统 untyped string
const E安卓系统 untyped string
const E推特机器人 untyped string
const E火狐浏览器 untyped string
type E用户代理版本号类 struct{Major int; Minor int; Patch int}
type E用户代理类型 struct{}
type E用户代理解析类 struct{VersionNo github.com/mileusna/useragent.VersionNo; OSVersionNo github.com/mileusna/useragent.VersionNo; URL string; String string; Name string; Version string; OS string; OSVersion string; Device string; Mobile bool; Tablet bool; Desktop bool; Bot bool}
func (E用户代理解析类).E为Edge浏览器() bool
func (E用户代理解析类).E为IE浏览器() bool
func (E用户代理解析类).E为IOS系统() bool
func (E用户代理解析类).E为Linux系统() bool
func (E用户代理解析类).E为MacOS系统() bool
func (E用户代理解析类).E为OperaMini浏览器() bool
func (E用户代理解析类).E为Opera浏览器() bool
func (E用户代理解析类).E为Safari浏览器() bool
func (E用户代理解析类).E为Windows系统() bool
func (E用户代理解析类).E为安卓系统() bool
func (E用户代理解析类).E为推特机器人() bool
func (E用户代理解析类).E为火狐浏览器() bool
func (E用户代理解析类).E为脸书机器人() bool
func (E用户代理解析类).E为谷歌机器人() bool
func (E用户代理解析类).E为谷歌浏览器() bool
func (E用户代理解析类).E为谷歌系统() bool
func (E用户代理解析类).E取浏览器名称() string
func (E用户代理解析类).E取版本号() string
func (E用户代理解析类).E取版本号2() string
func (E用户代理解析类).E取系统名称() string
func (E用户代理解析类).E取系统版本号() string
func (E用户代理解析类).E取系统版本号2() string
func (E用户代理解析类).E是否解析成功() bool
const E脸书机器人 untyped string
func E解析(文本 string) E用户代理解析类
const E谷歌机器人 untyped string
const E谷歌浏览器 untyped string
const E谷歌系统 untyped string
~~~

## src/cable (cable)

~~~go
func Debounce(f func(), interval time.Duration, options DebounceOptions) func()
type DebounceOptions struct{Immediate bool}
func SetInterval(f func() bool, interval time.Duration) func()
func SetTimeout(f func(), interval time.Duration) func()
func Throttle(f func(), interval time.Duration, options ThrottleOptions) func()
type ThrottleOptions struct{Immediate bool}
~~~

## src/chardet (chardet)

~~~go
var Codec map[string]golang.org/x/text/encoding.Encoding
var ErrUnknown error
func Mostlike(data []byte) string
func NeWriter(w io.Writer, codec string, bom bool) (io.Writer, error)
func NewReader(r io.Reader, codec string, data []byte) (io.Reader, error)
func Possible(data []byte) []string
var UTF32BE *utf32be
var UTF32LE *utf32le
~~~

## src/cookiejar (cookiejar)

~~~go
type Entry = entry
type Jar struct{psList PublicSuffixList; mu sync.Mutex; entries map[string]map[string]entry; nextSeqNum uint64}
func (*Jar).Cookies(u *net/url.URL) (cookies []*net/http.Cookie)
func (*Jar).Entries() map[string]map[string]Entry
func (*Jar).Get(key string) string
func (*Jar).JsonDeserialize(data []byte) error
func (*Jar).JsonSerialize() ([]byte, error)
func (*Jar).SetCookies(u *net/url.URL, cookies []*net/http.Cookie)
func (*Jar).SetEntries(entries map[string]map[string]Entry)
func New(o *Options) (*Jar, error)
type Options struct{PublicSuffixList PublicSuffixList}
type PublicSuffixList interface{PublicSuffix(domain string) string; String() string}
~~~

## src/gabs (gabs)

~~~go
type Container struct{object interface{}}
func (*Container).Array(hierarchy ...string) (*Container, error)
func (*Container).ArrayAppend(value interface{}, hierarchy ...string) error
func (*Container).ArrayAppendP(value interface{}, path string) error
func (*Container).ArrayConcat(value interface{}, hierarchy ...string) error
func (*Container).ArrayConcatP(value interface{}, path string) error
func (*Container).ArrayCount(hierarchy ...string) (int, error)
func (*Container).ArrayCountP(path string) (int, error)
func (*Container).ArrayElement(index int, hierarchy ...string) (*Container, error)
func (*Container).ArrayElementP(index int, path string) (*Container, error)
func (*Container).ArrayI(index int) (*Container, error)
func (*Container).ArrayOfSize(size int, hierarchy ...string) (*Container, error)
func (*Container).ArrayOfSizeI(size int, index int) (*Container, error)
func (*Container).ArrayOfSizeP(size int, path string) (*Container, error)
func (*Container).ArrayP(path string) (*Container, error)
func (*Container).ArrayRemove(index int, hierarchy ...string) error
func (*Container).ArrayRemoveP(index int, path string) error
func (*Container).Bytes() []byte
func (*Container).BytesIndent(prefix string, indent string) []byte
func (*Container).Children() []*Container
func (*Container).ChildrenMap() map[string]*Container
func (*Container).Data() interface{}
func (*Container).Delete(hierarchy ...string) error
func (*Container).DeleteP(path string) error
func (*Container).EncodeJSON(encodeOpts ...EncodeOpt) []byte
func (*Container).Exists(hierarchy ...string) bool
func (*Container).ExistsP(path string) bool
func (*Container).E取值(key string) int64
func (*Container).E取文本(key string) string
func (*Container).E取逻辑值(key string) bool
func (*Container).GetArrayAllData(s string) []*Container
func (*Container).GetArrayCount(s string) int
func (*Container).GetBool(key string) bool
func (*Container).GetInt(key string) int64
func (*Container).GetString(key string) string
func (*Container).Index(index int) *Container
func (*Container).JSONPointer(path string) (*Container, error)
func (*Container).MarshalJSON() ([]byte, error)
func (*Container).Merge(source *Container) error
func (*Container).MergeFn(source *Container, collisionFn func(destination interface{}, source interface{}) interface{}) error
func (*Container).Object(hierarchy ...string) (*Container, error)
func (*Container).ObjectI(index int) (*Container, error)
func (*Container).ObjectP(path string) (*Container, error)
func (*Container).Path(path string) *Container
func (*Container).S(hierarchy ...string) *Container
func (*Container).Search(hierarchy ...string) *Container
func (*Container).Set(value interface{}, hierarchy ...string) (*Container, error)
func (*Container).SetIndex(value interface{}, index int) (*Container, error)
func (*Container).SetJSONPointer(value interface{}, path string) (*Container, error)
func (*Container).SetP(value interface{}, path string) (*Container, error)
func (*Container).String() string
func (*Container).StringIndent(prefix string, indent string) string
func (*Container).ToInt() int
func (*Container).ToString() string
func DotPathToSlice(path string) []string
type EncodeOpt func(e *encoding/json.Encoder)
func EncodeOptHTMLEscape(doEscape bool) EncodeOpt
func EncodeOptIndent(prefix string, indent string) EncodeOpt
var ErrInvalidBuffer error
var ErrInvalidInputObj error
var ErrInvalidInputText error
var ErrInvalidPath error
var ErrInvalidQuery error
var ErrNotArray error
var ErrNotFound error
var ErrNotObj error
var ErrNotObjOrArray error
var ErrOutOfBounds error
var ErrPathCollision error
func JSONPointerToSlice(path string) ([]string, error)
func New() *Container
func ParseJSON(sample []byte) (*Container, error)
func ParseJSONBuffer(buffer io.Reader) (*Container, error)
func ParseJSONDecoder(decoder *encoding/json.Decoder) (*Container, error)
func ParseJSONFile(path string) (*Container, error)
func Wrap(root interface{}) *Container
~~~

## src/rwmutex (rwmutex)

~~~go
func New(safe ...bool) *RWMutex
type RWMutex struct{sync.RWMutex; safe bool}
func (*RWMutex).IsSafe() bool
func (*RWMutex).Lock()
func (*RWMutex).RLock()
func (*RWMutex).RUnlock()
func (*RWMutex).Unlock()
~~~

## src/sizedwaitgroup (sizedwaitgroup)

~~~go
func New(limit int) SizedWaitGroup
type SizedWaitGroup struct{Size int; current chan struct{}; wg sync.WaitGroup}
func (*SizedWaitGroup).Add()
func (*SizedWaitGroup).AddWithContext(ctx context.Context) error
func (*SizedWaitGroup).Done()
func (*SizedWaitGroup).Wait()
~~~

## webContentParser (webContentParser)

~~~go
type E网页内容解析器 struct{Document *github.com/PuerkitoBio/goquery.Document}
func (*E网页内容解析器).E解析(html string) *E网页内容解析器
func New网页内容解析器(html string) *github.com/PuerkitoBio/goquery.Document
~~~
