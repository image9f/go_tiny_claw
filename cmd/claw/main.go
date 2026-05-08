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

/*
// 伪造的工具注册表（用于测试Provider的工具提取能力）
type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition {
	return []schema.ToolDefinition{
		{
			Name:        "get_weather",
			Description: "获取指定城市的当前天气情况",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"city": map[string]interface{}{
						"type": "string",
					},
				},
				"required": []string{"city"},
			},
		},
	}
}

//
// 1. 伪造的大模型Provider
//
type mockProvider struct {
	turn int
}

// 模拟大模型的响应：第一轮请求执行bash，第二轮输出最终结果
func (m *mockProvider) Generate(ctx context.Context, msgs []schema.Message, tools []schema.ToolDefinition) (*schema.Message, error) {
	// 如果工具列表为空，说明这是引擎发起的 Phase 1：Thingking阶段
	if len(tools) == 0 {
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "【推理中】目标是检查文件。我不能直接盲猜，我需要先调用bash工具执行ls命令，看看当前目录下有什么，然后在做定夺。",
		}, nil
	}

	// 如果工具列表不为空，说明这是 Phase 2：Action阶段
	m.turn++
	if m.turn == 1 {
		//第一轮 Action：顺着刚才的Thinking，精准调用工具
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "让我来看看当前目录下有什么文件",
			ToolCalls: []schema.ToolCall{
				{ID: "call_123", Name: "bash", Arguments: []byte(`{"command": "ls -la"}`)},
			},
		}, nil
	}
	//第二轮 Action：直接总结退出
	return &schema.Message{
		Role:    schema.RoleAssistant,
		Content: "根据工具返回的的结果，我看到了main.go,任务完成",
	}, nil
}

func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	log.Printf(" -> [Mock 工具执行] 获取%s的天气中...\n", call.Name)
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "API 返回：今天是晴天，气温25度。",
		IsError:    false,
	}
}
*/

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
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// // 6. 下发一个必须通过真实工具才能完成的任务
	// prompt := "请调用工具读取下当前工作区目录下hello.txt文件的内容，并用一句话向我总结它说了什么"

	// 发起一个需要连贯物理动作的任务
	// prompt := `
	// 请帮我执行以下操作：
	// 1. 用bash查看下我当前电脑的go版本
	// 2. 帮我写一个简单的helloworld.go文件，输出"Hello, go-tiny-claw"
	// 3. 用bash编译并运行这个go文件，确认它能正常工作
	// `

	prompt := ` 
	我当前目录下有一个 server.go 文件。 
	请帮我把里面 "TODO: 增加鉴权逻辑" 下面的那个 if 语句，整个替换为： 
	if user == nil { 
		fmt.Println("Forbidden!") 
		return 
	}`

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("引擎运行崩溃：%v", err)
	}
}

/*
//
// 2. 伪造的Tool Registry
//
type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition {
	//为了让Phase 2能检测到工具，这里返回一个伪造的工具定义数组
	return []schema.ToolDefinition{{Name: "bash"}}
}

func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	// 直接返回一段伪造的终端输出
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "-rw-r--r--  1 user group 234 Oct 24 10:00 main.go\n",
		IsError:    false,
	}
}


// 3. 组装运行
func main() {
	// 获取当前执行目录作为WorkDir 物理边界
	workDir, _ := os.Getwd()

	p := &mockProvider{}
	r := &mockRegistry{}

	// 实例化核心引擎
	eng := engine.NewAgentEngine(p, r, workDir, true)

	// 发起任务指令
	err := eng.Run(context.Background(), "帮我检查当前目录的文件")
	if err != nil {
		log.Fatalf("引擎崩溃：%s\n", err)
	}
}
*/
