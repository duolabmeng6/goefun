// Package ginhelper 为 Gin 提供请求取值、结构体校验、上传和路由辅助函数。
package ginhelper

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/gogf/gf/v2/util/gvalid"

	"github.com/duolabmeng6/goefun/v3/convert"
	gofile "github.com/duolabmeng6/goefun/v3/file"
	"github.com/duolabmeng6/goefun/v3/ginhelper/errorx"
)

// iauto 依次查找路径、查询、表单、Cookie、请求头和 JSON 中的非空值，全部缺失时使用默认值。
func iauto(c *gin.Context, 规则 string, 默认值 string) string {
	for _, source := range []string{"path", "get", "post", "cookie", "header", "json"} {
		if source == "json" && !strings.Contains(c.GetHeader("Content-Type"), "application/json") {
			break
		}
		if value := I(c, source+"."+规则, ""); value != "" {
			return value
		}
	}
	return 默认值
}

// ItoInt64 将 [I] 取得的文本按 core 的转换规则转为 int64。需要明确的格式错误时请先验证输入。
func ItoInt64(c *gin.Context, 规则 string, 默认值 string) int64 {
	return convert.E到整数(I(c, 规则, 默认值))
}

// IVerify 用 [I] 取值并应用 GoFrame 校验规则及错误消息。校验失败时仍返回取到的文本，并同时返回错误。
func IVerify(c *gin.Context, 规则 string, 默认值 string, 验证规则 string, 验证规则消息 string) (string, error) {
	Val := I(c, 规则, 默认值)
	err := gvalid.New().Rules(验证规则).
		Messages(验证规则消息).
		Data(Val).Run(context.Background())
	return Val, err
}

// I 从 Gin 请求中读取单个参数。可用 get、post、path、header、cookie 或 json 加点号和字段名指定来源。
//
// 不指定来源时依次取路径、查询、表单、Cookie、请求头和 JSON 的首个非空值。仅对 application/json 请求自动检查 JSON。空值使用默认值，显式读取损坏的 JSON 时返回空串。规则只使用前两段。
func I(c *gin.Context, 规则 string, 默认值 string) string {
	source, name, ok := strings.Cut(规则, ".")
	if !ok {
		return iauto(c, 规则, 默认值)
	}
	name, _, _ = strings.Cut(name, ".")
	var value string
	switch source {
	case "get":
		value = c.Query(name)
	case "post":
		value = c.PostForm(name)
	case "path":
		value = c.Param(name)
	case "header":
		value = c.GetHeader(name)
	case "cookie":
		value, _ = c.Cookie(name)
	case "json":
		var body map[string]any
		if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
			return ""
		}
		if item, ok := body[name]; ok {
			value = fmt.Sprint(item)
		}
	}
	if value == "" {
		return 默认值
	}
	return value
}

// IAll 合并 JSON 对象或表单与 URL 查询参数，同名字段以查询参数为准。表单与查询每键只取首个值，解析错误会被忽略。
//
// 不包含路径、Cookie 和请求头。如需这些来源可用 [I]。
func IAll(c *gin.Context) map[string]interface{} {
	result := make(map[string]any)
	merge := func(values url.Values) {
		for key, items := range values {
			if len(items) > 0 {
				result[key] = items[0]
			}
		}
	}
	if strings.Contains(c.GetHeader("Content-Type"), "application/json") {
		// JSON null 会把目标映射置为 nil，查询参数仍需有可写的目标。
		var body map[string]any
		if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil && body != nil {
			result = body
		}
	} else if c.Request.ParseForm() == nil {
		merge(c.Request.PostForm)
	}
	merge(c.Request.URL.Query())
	return result
}

// E获取文件 保存指定表单字段中的一个上传文件，返回目标路径或错误。
//
// 目录参数与上传文件名直接拼接，应传入以路径分隔符结尾的受控目录。传空串时使用 ./upload/。同名文件可能被覆盖，请先校验文件名、大小和内容。
func E获取文件(c *gin.Context, 表单名称 string, 上传路径 string) (string, error) {
	if 上传路径 == "" {
		上传路径 = "./upload/"
	}
	file, err := c.FormFile(表单名称)
	if err != nil {
		return "", err
	}
	上传路径 = 上传路径 + file.Filename
	err = c.SaveUploadedFile(file, 上传路径)
	if err != nil {
		return "", err
	}
	return 上传路径, nil
}

// E获取多个文件 保存名为“表单名称[]”的多份上传文件，路径规则见 [E获取文件]。
//
// 表单解析失败时返回空路径列表和一项解析错误。返回路径按上传顺序排列，全部成功时错误切片为 nil，否则每个位置记录相应的错误或 nil。
func E获取多个文件(c *gin.Context, 表单名称 string, 上传路径 string) ([]string, []error) {
	if 上传路径 == "" {
		上传路径 = "./upload/"
	}
	form, err := c.MultipartForm()
	if err != nil {
		return nil, []error{err}
	}
	files := form.File[表单名称+"[]"]
	var paths []string
	var failures []error
	for i, file := range files {
		dest := 上传路径 + file.Filename
		paths = append(paths, dest)
		if err := c.SaveUploadedFile(file, dest); err != nil {
			if failures == nil {
				failures = make([]error, len(files))
			}
			failures[i] = err
		}
	}
	return paths, failures
}

// E加载html模板路径 按文件匹配模式为 Gin 引擎加载 HTML 模板。应在注册路由前调用，模式无匹配或模板无效可能 panic。
func E加载html模板路径(r *gin.Engine, 模板路径 string) {
	r.LoadHTMLGlob(模板路径)
}

// Verify 依据结构体标签读取并校验参数，依次写入 dst 指向的可导出字段。dst 须为非 nil 的结构体指针。
//
// 优先读取 i 标签，其次读取完整的 json 标签。default、rule、msg 分别提供默认值、校验规则和错误消息。首个错误即停止，先前赋值不会回滚。
//
// 支持字符串、布尔值和 int、uint 及其 16、32、64 位类型。仅文本 true 表示真，数字转换错误不会单独返回。
func Verify(c *gin.Context, dst interface{}) error {
	ptr := reflect.ValueOf(dst)
	if ptr.Kind() != reflect.Ptr || ptr.IsNil() || ptr.Elem().Kind() != reflect.Struct {
		return errors.New("应使用指针传入变量 例如 验证(&user)")
	}
	value := ptr.Elem()
	typ := value.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		tag := field.Tag
		key := tag.Get("i")
		if key == "" {
			key = tag.Get("json")
		}
		if key == "" {
			continue
		}
		v, err := IVerify(c, key, tag.Get("default"), tag.Get("rule"), tag.Get("msg"))
		if err != nil {
			return err
		}
		switch fieldType := field.Type.Kind(); fieldType {
		case reflect.Int, reflect.Int16, reflect.Int32, reflect.Int64:
			typedV, _ := strconv.ParseInt(v, 10, 64)
			value.Field(i).SetInt(typedV)
		case reflect.String:
			value.Field(i).SetString(v)
		case reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			typedV, _ := strconv.ParseUint(v, 10, 64)
			value.Field(i).SetUint(typedV)
		case reflect.Bool:
			value.Field(i).SetBool(v == "true")
		default:
			log.Printf("field type %s not support yet", fieldType)
		}
	}
	return nil
}

// AutoVerifyHandler 将控制器包装成 Gin 路由。支持只接收 *gin.Context 的函数，或同时接收请求结构体指针的函数。
//
// 两参数形式先执行 [Verify]，处理函数可自行响应，或返回 (gin.H, error)。校验或业务失败时按 HTTP 200 输出含 status、code、msg 的 JSON。函数签名不匹配可能 panic。
func AutoVerifyHandler(handlerFunc interface{}) func(*gin.Context) {
	value := reflect.ValueOf(handlerFunc)
	if value.Kind() != reflect.Func || value.IsNil() {
		panic("路由处理函数应为函数")
	}
	typ := value.Type()
	if typ.NumIn() < 1 || typ.NumIn() > 2 || !reflect.TypeOf((*gin.Context)(nil)).AssignableTo(typ.In(0)) {
		panic("路由处理函数应接收 *gin.Context 和可选的请求结构体指针")
	}
	if typ.NumIn() == 1 {
		return func(c *gin.Context) { value.Call([]reflect.Value{reflect.ValueOf(c)}) }
	}
	if typ.In(1).Kind() != reflect.Ptr || typ.In(1).Elem().Kind() != reflect.Struct {
		panic("控制器第二个参数应为请求结构体指针")
	}
	return func(c *gin.Context) { proxyHandlerFunc(c, handlerFunc) }
}

// proxyHandlerFunc 为控制器的第二个参数创建请求结构体，校验后反射调用，并写入成功或错误响应。
func proxyHandlerFunc(ctx *gin.Context, handlerFunc interface{}) {
	fn := reflect.ValueOf(handlerFunc)
	req := reflect.New(fn.Type().In(1).Elem())
	if err := Verify(ctx, req.Interface()); err != nil {
		ctx.JSON(200, gin.H{"status": 1, "code": 400, "msg": err.Error()})
		return
	}
	vals := fn.Call([]reflect.Value{reflect.ValueOf(ctx), req})
	if len(vals) == 0 {
		return
	}
	if len(vals) != 2 {
		panic("路由处理函数应返回 (gin.H, error) 或无返回值")
	}
	if err, ok := vals[1].Interface().(error); ok && err != nil {
		code := 400
		if e, ok := err.(*errorx.CodeError); ok {
			code = e.Data().Code
		}
		ctx.JSON(200, gin.H{"status": 1, "code": code, "msg": err.Error()})
		return
	}
	if data, ok := vals[0].Interface().(gin.H); ok && data != nil {
		ctx.JSON(200, data)
	}
}

// NewError 构造带业务码和消息的错误。由 [AutoVerifyHandler] 处理时，业务码放在响应体的 code 字段中。
func NewError(code int, msg string) error {
	return errorx.NewCodeError(code, msg)
}

// CopyStruct 按字段顺序浅复制两个非 nil 结构体指针指向的值。目标须有足够的可写字段，名称和类型须一一匹配。
//
// 空指针、不可导出字段或字段不匹配时返回错误并保持目标不变。目标多出的字段不参与复制。
func CopyStruct(src interface{}, dst interface{}) error {
	a, b := reflect.ValueOf(src), reflect.ValueOf(dst)
	if a.Kind() != reflect.Ptr || b.Kind() != reflect.Ptr {
		return errors.New("参数必须为指针")
	}
	a, b = a.Elem(), b.Elem()
	if a.Kind() != reflect.Struct || b.Kind() != reflect.Struct {
		return errors.New("参数必须为结构体指针")
	}
	if a.NumField() > b.NumField() {
		return errors.New("结构体字段不足")
	}
	for i := 0; i < a.NumField(); i++ {
		x, y := a.Type().Field(i), b.Type().Field(i)
		if x.Name != y.Name || !x.IsExported() || !b.Field(i).CanSet() {
			return errors.New("结构体字段不匹配")
		}
		if x.Type != y.Type {
			return errors.New("结构体字段类型不匹配")
		}
	}
	for i := 0; i < a.NumField(); i++ {
		b.Field(i).Set(a.Field(i))
	}
	return nil
}

// E绑定静态文件目录 将目录下的直接子目录和文件按名称注册到网站根路径。请使用仅含公开资源的目录，避免与已有路由冲突。
func E绑定静态文件目录(r *gin.Engine, 静态目录路径 string) {
	var 目录名数组 []string
	var 文件名数组 []string
	// 检索目录
	gofile.E目录枚举子目录(静态目录路径, &目录名数组, false, false)
	for _, 目录名 := range 目录名数组 {
		r.Static("/"+目录名, 静态目录路径+"/"+目录名)
	}
	//静态文件
	gofile.E文件枚举(静态目录路径, "", &文件名数组, false, false)
	for _, 文件名 := range 文件名数组 {
		r.StaticFile("/"+文件名, 静态目录路径+"/"+文件名)
	}

	//r.Static("/sdk", "./public/sdk")
	//r.Static("/pages", "./public/pages")
	//r.Static("/js", "./public/js")
	//r.StaticFile("/logo.png", "./public/logo.png")

}
