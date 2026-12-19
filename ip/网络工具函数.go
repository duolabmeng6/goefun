package ip

import (
	"github.com/duolabmeng6/goefun/v3/httpclient"
	"github.com/duolabmeng6/goefun/v3/keyvalue"
	"github.com/duolabmeng6/goefun/v3/text"
)

// queryIP 在调用时使用新建客户端执行请求。测试可单独替换请求步骤，避免访问公网。
var queryIP = (*httpclient.Ehttp).Get

// E获取本机ip 访问外部服务，尝试解析当前出口地址。网络请求失败或未找到标记时返回空串。
//
// 该接口依赖外部站点的响应格式，运行时会向服务端发起请求。
func E获取本机ip() string {
	http := httpclient.NewHttp()
	ret, err := queryIP(http, "https://www.taobao.com/help/getip.php")
	if err != nil {
		return ""
	}
	return text.StrCut(ret, `{ip:"$"}`)
}

// E获取ip信息 向外部服务查询一个 IP 地址，把国家、地区、城市和运营商用空格连接。
//
// 网络请求失败时返回空串。服务使用明文 HTTP，输入应为可公开查询的 IP 地址，返回信息仅作参考。
func E获取ip信息(ip string) string {
	http := httpclient.NewHttp()
	ret, err := queryIP(http, "http://ip.taobao.com/service/getIpInfo.php?ip="+ip)
	if err != nil {
		return ""
	}
	json := keyvalue.New存取键值表()
	json.LoadFromJsonString(ret)
	return text.E格式化文本("%s %s %s %s",
		json.GetString("data.country"),
		json.GetString("data.region"),
		json.GetString("data.city"),
		json.GetString("data.isp"),
	)
}
