// Package ginhelper 为 Gin 提供请求取值、结构体校验、上传和路由辅助函数。
package ginhelper

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"runtime"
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
	//如果没有则为自动模式 从path,get,post,cookie,header,json中获取
	var 变量值 string
	if 变量值 = I(c, "path."+规则, ""); 变量值 != "" {
		return 变量值
	}
	if 变量值 = I(c, "get."+规则, ""); 变量值 != "" {
		return 变量值
	}
	if 变量值 = I(c, "post."+规则, ""); 变量值 != "" {
		return 变量值
	}
	if 变量值 = I(c, "cookie."+规则, ""); 变量值 != "" {
		return 变量值
	}
	if 变量值 = I(c, "header."+规则, ""); 变量值 != "" {
		return 变量值
	}
	//检查 content-type 如果是 application/json 则从json中获取
	if strings.Contains(c.GetHeader("Content-Type"), "application/json") {
		if 变量值 = I(c, "json."+规则, ""); 变量值 != "" {
			return 变量值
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
	//	c.JSON(http.StatusOK, gin.H{
	//		"getid":    ginhelper.I(c, "get.getid", "0"),
	//		"postid":   ginhelper.I(c, "post.postid", "0"),
	//		"pathid":   ginhelper.I(c, "path.pathid", "3"),
	//		"headerid": ginhelper.I(c, "header.headerid", "4"),
	//		"cookieid": ginhelper.I(c, "cookie.cookieid", "5"),
	//		"jsonid":   ginhelper.I(c, "json.jsonid", "5"),
	//		"任意位置":     ginhelper.I(c, "username", "5"),
	//		"password": ginhelper.I(c, "password", "aaaaaaa"),
	//		"ccc":      ginhelper.I(c, "cc", "cc"),
	//	})
	//分析rule规则,获取get,post,path,cookie,header,json '变量类型.变量名/修饰符',['默认值']
	//I('get.id'); 分割文本 以.分割 获取第一个元素
	var 变量值 string
	分割参数 := strings.Split(规则, ".")
	if len(分割参数) < 2 {
		return iauto(c, 规则, 默认值)
	}
	变量类型 := 分割参数[0]
	变量名 := 分割参数[1]
	//fmt.Print(变量类型, " ", 变量名, "\n")
	if 变量类型 == "get" {
		变量值 = c.Query(变量名)
	}
	if 变量类型 == "post" {
		变量值 = c.PostForm(变量名)
	}
	if 变量类型 == "path" {
		变量值 = c.Param(变量名)
	}
	if 变量类型 == "header" {
		变量值 = c.GetHeader(变量名)
	}
	if 变量类型 == "cookie" {
		变量值, _ = c.Cookie(变量名)
	}
	if 变量类型 == "json" {
		var jsonData map[string]interface{}
		if err := c.ShouldBindBodyWith(&jsonData, binding.JSON); err != nil {
			return ""
		}
		if _, ok := jsonData[变量名]; ok {
			变量值 = fmt.Sprintf("%v", jsonData[变量名])
		}
	}
	if 变量值 == "" {
		return 默认值
	} else {
		return 变量值
	}
}

// IAll 合并 JSON 对象或表单与 URL 查询参数，同名字段以查询参数为准。表单与查询每键只取首个值，解析错误会被忽略。
//
// 不包含路径、Cookie 和请求头。如需这些来源可用 [I]。
func IAll(c *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})
	// 判断是否是 json 请求
	contentType := c.GetHeader("Content-Type")
	if strings.Contains(contentType, "application/json") {
		// 从 JSON 中获取参数
		if err := c.ShouldBindBodyWith(&result, binding.JSON); err != nil {
			// 处理错误情况
		}
	} else {
		err := c.Request.ParseForm()
		if err == nil {
			formData := c.Request.PostForm
			for key, values := range formData {
				if len(values) > 0 {
					result[key] = values[0]
				}
			}
		}
	}

	// 从 GET 请求中获取参数
	queryParams := c.Request.URL.Query()
	for key, values := range queryParams {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}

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
// 需先确保请求是有效的 multipart 表单，解析失败时可能 panic。返回路径按上传顺序排列，全部成功时错误切片为 nil，否则每个位置记录相应的错误或 nil。
func E获取多个文件(c *gin.Context, 表单名称 string, 上传路径 string) ([]string, []error) {
	if 上传路径 == "" {
		上传路径 = "./upload/"
	}
	form, _ := c.MultipartForm()
	files := form.File[表单名称+"[]"]
	var 上传文件路径 []string
	var 上传文件路径错误 []error
	for _, file := range files {
		新上传路径 := 上传路径 + file.Filename
		err := c.SaveUploadedFile(file, 新上传路径)
		上传文件路径 = append(上传文件路径, 新上传路径)
		上传文件路径错误 = append(上传文件路径错误, err)
	}
	//检查 上传文件路径错误 是否有错误 如果有则返回 如果没有错误值返回 nil
	for _, err := range 上传文件路径错误 {
		if err != nil {
			return 上传文件路径, 上传文件路径错误
		}
	}
	return 上传文件路径, nil
}

// E加载html模板路径 按文件匹配模式为 Gin 引擎加载 HTML 模板。应在注册路由前调用，模式无匹配或模板无效可能 panic。
func E加载html模板路径(r *gin.Engine, 模板路径 string) {
	//加载模板路径
	//     例如 模板文件在 /view/index.html
	//     ginhelper.E加载html模板路径(r, "view/*")
	//     使用
	//		c.HTML(http.StatusOK, "index.html", gin.H{
	//			"title": "Main website",
	//		})
	r.LoadHTMLGlob(模板路径)
}

// Verify 依据结构体标签读取并校验参数，依次写入 dst 指向的可导出字段。dst 须为非 nil 的结构体指针。
//
// 优先读取 i 标签，其次读取完整的 json 标签。default、rule、msg 分别提供默认值、校验规则和错误消息。首个错误即停止，先前赋值不会回滚。
//
// 支持字符串、布尔值和 int、uint 及其 16、32、64 位类型。仅文本 true 表示真，数字转换错误不会单独返回。
func Verify(c *gin.Context, dst interface{}) error {
	typ := reflect.TypeOf(dst)
	// 首先判断传入参数的类型
	if !(typ.Kind() == reflect.Ptr && typ.Elem().Kind() == reflect.Struct) {
		return errors.New("应使用指针传入变量 例如 验证(&user)")
	}

	// 拿到指针所指向的元素的类型
	typ = typ.Elem()
	// 拿到指针所指向的元素的值
	value := reflect.ValueOf(dst).Elem()

	// 遍历每一个字段
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// 忽略非导出字段
		if !field.IsExported() {
			//log.Printf("field %s is not exported, ignore", field.Name)
			continue
		}

		// 判断是否设置了这个tag
		TagI := field.Tag.Get("i")
		if TagI == "" {
			TagI = field.Tag.Get("json")
			if TagI == "" {
				continue
			}
		}
		TagDafault := field.Tag.Get("default")
		// 如果 TagDafault 为空则使用默认值
		if TagDafault == "" {
			TagDafault = ""
		}
		TagRule := field.Tag.Get("rule")
		if TagRule == "" {
			TagRule = ""
		}
		TagMsg := field.Tag.Get("msg")
		if TagMsg == "" {
			TagMsg = ""
		}
		v, err := IVerify(c, TagI, TagDafault, TagRule, TagMsg)
		if err != nil {
			return err //遇到错误直接返回
		}
		//v := "123"

		// 根据类型来设置值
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
	// 获取参数数量
	paramNum := reflect.TypeOf(handlerFunc).NumIn()
	valueFunc := reflect.ValueOf(handlerFunc)
	funcType := reflect.TypeOf(handlerFunc)
	if funcType.Kind() != reflect.Func {
		panic("路由处理函数应为函数")
	}
	if paramNum > 1 {
		//判断第二个参数是否为指针
		if funcType.In(1).Kind() != reflect.Ptr {
			//输出当前函数的名称
			funName := runtime.FuncForPC(reflect.ValueOf(handlerFunc).Pointer()).Name()
			panic(funName + "错误控制器的第二个参数req应为指针类型 例如 Index(c *gin.Context, req *Requests.IndexRequest)")
		}
	}
	return func(context *gin.Context) {
		// 只有一个参数说明是未重构的 HandlerFunc
		if paramNum == 1 {
			valueFunc.Call(valOf(context))
		} else {
			proxyHandlerFunc(context, handlerFunc)
		}
	}
}

// proxyHandlerFunc 为控制器的第二个参数创建请求结构体，校验后反射调用，并写入成功或错误响应。
func proxyHandlerFunc(ctx *gin.Context, handlerFunc interface{}) {
	funcType := reflect.TypeOf(handlerFunc)
	// 获取第二个参数的类型
	typeParam := funcType.In(1).Elem()
	// 创建实例
	param := reflect.New(typeParam).Interface()
	// 绑定参数到 struct
	err := Verify(ctx, param)
	if err != nil {
		ctx.JSON(200, gin.H{
			"status": 1,
			"code":   400,
			"msg":    err.Error(),
		})
		return
	}

	// 调用真实 HandlerFunc
	vals := reflect.ValueOf(handlerFunc).Call(valOf(ctx, param))
	// 获取返回值
	if len(vals) > 0 {
		// 获取第一个返回值
		val := vals[0]
		err := vals[1]
		// 判断返回值是否为 error
		if !err.IsNil() {
			// 判断是否为 CodeError
			switch e := err.Interface().(type) {
			case *errorx.CodeError:
				ctx.JSON(200, gin.H{
					"status": 1,
					"code":   e.Data().Code,
					"msg":    e.Error(),
				})
				return
			}
			ctx.JSON(200, gin.H{
				"code":   400,
				"status": 1,
				"msg":    err.Interface().(error).Error(),
			})
			return
		}
		// 判断是否为 nil 如果是则不输出
		if val.IsValid() && val.IsNil() == false {
			ctx.JSON(200, val.Interface().(gin.H))
		}
	}

}

// valOf 将实参依次转换为反射调用需要的值列表。
func valOf(i ...interface{}) []reflect.Value {
	var rt []reflect.Value
	for _, i2 := range i {
		rt = append(rt, reflect.ValueOf(i2))
	}
	return rt
}

// NewError 构造带业务码和消息的错误。由 [AutoVerifyHandler] 处理时，业务码放在响应体的 code 字段中。
func NewError(code int, msg string) error {
	return errorx.NewCodeError(code, msg)
}

// CopyStruct 按字段顺序浅复制两个非 nil 结构体指针指向的值。目标须有足够的可写字段，名称和类型须一一匹配。
//
// 字段不匹配时返回错误，已写入的字段不会回滚。字段数不足、空指针或不可写字段可能导致 panic。
func CopyStruct(src interface{}, dst interface{}) error {
	srcType := reflect.TypeOf(src)
	dstType := reflect.TypeOf(dst)
	if srcType.Kind() != reflect.Ptr || dstType.Kind() != reflect.Ptr {
		return errors.New("参数必须为指针")
	}
	srcValue := reflect.ValueOf(src).Elem()
	dstValue := reflect.ValueOf(dst).Elem()
	if srcType.Elem().Kind() != reflect.Struct || dstType.Elem().Kind() != reflect.Struct {
		return errors.New("参数必须为结构体指针")
	}
	for i := 0; i < srcType.Elem().NumField(); i++ {
		srcField := srcType.Elem().Field(i)
		dstField := dstType.Elem().Field(i)
		if srcField.Name != dstField.Name {
			return errors.New("结构体字段不匹配")
		}
		if srcField.Type != dstField.Type {
			return errors.New("结构体字段类型不匹配")
		}
		if !srcField.Type.AssignableTo(dstField.Type) {
			return errors.New("结构体字段类型不匹配")
		}
		dstValue.Field(i).Set(srcValue.Field(i))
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
