package cosyvoice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/duolabmeng6/goefun/v2/voice"
	"github.com/duolabmeng6/goefun/v2/voice/cosyvoice"
)

// localCloner 用本地服务模拟百炼，所有示例都不会访问远程账号。
func localCloner() (*cosyvoice.Cloner, func()) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct{ Input map[string]any }
		_ = json.NewDecoder(r.Body).Decode(&p)
		switch p.Input["action"] {
		case "create_voice":
			fmt.Fprint(w, `{"output":{"voice_id":"demo"}}`)
		case "query_voice":
			fmt.Fprint(w, `{"output":{"voice_id":"demo","status":"OK"}}`)
		case "list_voice":
			fmt.Fprint(w, `{"output":{"voice_list":[{"voice_id":"demo","status":"OK"}]}}`)
		case "delete_voice":
			fmt.Fprint(w, `{"request_id":"local-delete"}`)
		}
	}))
	c, _ := cosyvoice.NewCloner(voice.Config{BaseURL: s.URL, APIKey: "demo"})
	return c, s.Close
}

// 用指定模型创建复刻客户端。构造阶段不会上传文件。
func ExampleNewCloner() {
	c, err := cosyvoice.NewCloner(voice.Config{APIKey: "demo", Options: voice.Options{"model": cosyvoice.CloneModel}})
	fmt.Println(c != nil, err)
	// Output: true <nil>
}

// 本地预览自动生成的前缀。
func ExampleCloner_BuildPayload() {
	c, _ := cosyvoice.NewCloner(voice.Config{APIKey: "demo"})
	p, err := c.BuildPayload("https://example.com/sample.wav", cosyvoice.CloneOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(p["model"], p["input"].(map[string]any)["prefix"])
	// Output: voice-enrollment vh9c4c3ddf
}

// 向本地服务提交模拟音色，保存返回的编号和配套模型。
func ExampleCloner_Create() {
	c, stop := localCloner()
	defer stop()
	result, err := c.Create(context.Background(), "https://example.com/sample.wav", cosyvoice.CloneOptions{Prefix: "demo"})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.VoiceID, result.TargetModel)
	// Output: demo cosyvoice-v3.5-flash
}

// 查看本地模拟音色的部署状态。
func ExampleCloner_Query() {
	c, stop := localCloner()
	defer stop()
	info, err := c.Query(context.Background(), "demo")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(info.VoiceID, info.Status)
	// Output: demo OK
}

// 按前缀取第一页音色。
func ExampleCloner_List() {
	c, stop := localCloner()
	defer stop()
	rows, err := c.List(context.Background(), "demo", 0, 10)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, v := range rows {
		fmt.Println(v.VoiceID, v.Status)
	}
	// Output: demo OK
}

// 等待本地模拟的音色就绪，首次查询即返回成功。
func ExampleCloner_Wait() {
	c, stop := localCloner()
	defer stop()
	info, err := c.Wait(context.Background(), "demo", 1, 0)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(info.Status)
	// Output: OK
}

// 仅向本地模拟服务发起删除请求并获取请求编号。
func ExampleCloner_Delete() {
	c, stop := localCloner()
	defer stop()
	id, err := c.Delete(context.Background(), "demo")
	fmt.Println(id, err)
	// Output: local-delete <nil>
}
