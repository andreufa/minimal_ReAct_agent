package agent

import (
	"agent-obselvable/config"
	"context"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
)

// New собирает ReAct-агента: модель DeepSeek + инструмент add.
func New(ctx context.Context, cfg *config.Config) (*react.Agent, error) {
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey: cfg.ModelApiKey,
		Model:  "deepseek-chat",
	})
	if err != nil {
		return nil, err
	}

	addTool, err := utils.InferTool("add", "Складывает два целых числа", add)
	if err != nil {
		return nil, err
	}

	return react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{addTool},
		},
		MaxStep: 10,
	})
}
