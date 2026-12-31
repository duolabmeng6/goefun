package ip

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"net/url"
	"strings"

	"github.com/duolabmeng6/goefun/v2/convert"
	"github.com/duolabmeng6/goefun/v2/httpclient"
	"github.com/duolabmeng6/goefun/v2/text"
)

// queryIP 在调用时使用新建客户端执行请求。测试可单独替换请求步骤，避免访问公网。
var queryIP = (*httpclient.Ehttp).Get

// lookup 只使用成功的响应正文。每次查询有独立会话，单次超时为 15 秒。
func lookup(address string) string {
	c := httpclient.NewHttp().SetTimeOut(15)
	s, err := queryIP(c, address)
	if code := c.E取状态码(); err != nil || code != 0 && (code < 200 || code >= 300) {
		return ""
	}
	return s
}

// E获取本机ip 访问外部服务，尝试解析当前出口地址。网络请求失败或未找到标记时返回空串。
//
// 该接口依赖外部站点的响应格式，运行时会向服务端发起请求。
func E获取本机ip() string {
	return text.StrCut(lookup("https://www.taobao.com/help/getip.php"), "{ip:\"$\"}")
}

// E获取ip信息 向外部服务查询一个 IP 地址，把国家、地区、城市和运营商用空格连接。
//
// 请求或解析失败、服务报告错误或四个字段都缺失时返回空串。部分字段缺失时保留原来的位置。
// 服务使用明文 HTTP，输入应为可公开查询的 IP 地址，返回信息仅作参考。
func E获取ip信息(ip string) string {
	s := lookup("http://ip.taobao.com/service/getIpInfo.php?ip=" + url.QueryEscape(ip))
	var r struct {
		Code json.Number `json:"code"`
		Data struct {
			Country any `json:"country"`
			Region  any `json:"region"`
			City    any `json:"city"`
			ISP     any `json:"isp"`
		} `json:"data"`
	}
	if s == "" || jsonv2.Unmarshal([]byte(s), &r) != nil || r.Code != "" && r.Code != "0" {
		return ""
	}
	d := r.Data
	fields := []string{convert.E到文本(d.Country), convert.E到文本(d.Region), convert.E到文本(d.City), convert.E到文本(d.ISP)}
	if fields[0] == "" && fields[1] == "" && fields[2] == "" && fields[3] == "" {
		return ""
	}
	return strings.Join(fields, " ")
}
