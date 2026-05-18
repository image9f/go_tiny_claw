package main

import (
	"context"
	"log"
	"os"

	// "github.com/image9f/go-tiny-claw/internal/provider"
	"github.com/image9f/go-tiny-claw/internal/engine"
	"github.com/image9f/go-tiny-claw/internal/provider"
	"github.com/image9f/go-tiny-claw/internal/tools"
	// "github.com/image9f/go-tiny-claw/internal/tools"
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

	//【新增挂载】
	registry.Registry(tools.NewEditFileTool(workDir))

	// 5. 实例化并运行引擎，开启EnableThinking = true（开启慢思考阶段）
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)

	// prompt := `
	// 我当前目录下有一个 server.go 文件。
	// 请帮我把里面 "TODO: 增加鉴权逻辑" 下面的那个 if 语句，整个替换为：
	// if user == nil {
	// 	fmt.Println("Forbidden!")
	// 	return
	// }`

	prompt := `
	我当前目录下有 a.txt, b.txt, c.txt三个文件。
	为了节省时间，请你同时一次性读取这三个文件，并将它们的内容综合起来，告诉我它们分别记录了什么领域的信息。
	`

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("引擎运行崩溃：%v", err)
	}
}
