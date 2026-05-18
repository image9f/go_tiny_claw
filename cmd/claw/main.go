package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	// "github.com/image9f/go-tiny-claw/internal/provider"
	"github.com/image9f/go-tiny-claw/internal/engine"
	"github.com/image9f/go-tiny-claw/internal/feishu"
	"github.com/image9f/go-tiny-claw/internal/provider"
	"github.com/image9f/go-tiny-claw/internal/tools"

	// "github.com/image9f/go-tiny-claw/internal/tools"
	"github.com/larksuite/oapi-sdk-go/v3/core/httpserverext"
)

func main() {

	//确保已经设置 MINIMAX_API_KEY
	if os.Getenv("MINIMAX_API_KEY") == "" {
		log.Fatal("请先导出 MINIMAX_API_KEY 环境变量")
	}

	// 1. 获取工作区物理边界
	workDir, _ := os.Getwd()

	// 2. 初始化真实的Provider大脑（指向MINIMAX M2.7)
	// llmProvider := provider.NewZhipuClaudeProvider("glm-4.5-air")
	llmProvider := provider.NewMinimaxClaudeProvider("minimax-m2.7")

	// 3. 初始化真实的Tool Registry
	registry := tools.NewRegistry()

	// 4. 挂载工具集
	registry.Registry(tools.NewReadFileTool(workDir))
	registry.Registry(tools.NewBashTool(workDir))
	registry.Registry(tools.NewWriteFileTool(workDir))
	registry.Registry(tools.NewEditFileTool(workDir))

	// 5. 实例化并运行引擎，开启EnableThinking = true（开启慢思考阶段）
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)

	// 2. 初始化飞书Bot调度器
	bot := feishu.NewFeishuBot(eng)
	handler := httpserverext.NewEventHandlerFunc(bot.GetEventDispatcher())

	// 3. 注册路由并启动HTTP服务
	// http.HandleFunc("/webhook/event", handler)
	http.HandleFunc("/webhook/event", func(w http.ResponseWriter, r *http.Request) {
		// 飞书验证回调地址时会 POST 一个 JSON：{"challenge":"xxx"}
		// 需要原样返回 challenge 才能通过校验
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		var req map[string]interface{}
		if err := json.Unmarshal(body, &req); err == nil {
			if ch, ok := req["challenge"]; ok {
				log.Println("[Feishu] 响应 Challenge 校验")
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"challenge": ch,
				})
				return
			}
		}

		// 正常事件回调，恢复 body 后交由 SDK handler 处理
		r.Body = io.NopCloser(bytes.NewReader(body))
		handler(w, r)
	})

	port := ":48080"
	log.Printf(" go-tiny-claw 飞书服务端已启动，正在监听%s端口\n", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("服务器启动失败：%v", err)
	}

	// prompt := `
	// 我当前目录下有 a.txt, b.txt, c.txt三个文件。
	// 为了节省时间，请你同时一次性读取这三个文件，并将它们的内容综合起来，告诉我它们分别记录了什么领域的信息。
	// `

	// err := eng.Run(context.Background(), prompt)
	// if err != nil {
	// 	log.Fatalf("引擎运行崩溃：%v", err)
	// }
}
