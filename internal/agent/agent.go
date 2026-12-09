package agent

import (
	"agent-obselvable/config"
	"context"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
)

// New собирает ReAct-агента: DeepSeek (по умолчанию) или локальную Ollama-модель.
func New(ctx context.Context, cfg *config.Config) (*react.Agent, error) {
	var (
		chatModel model.ToolCallingChatModel
		err       error
	)

	if cfg.OllamaModel != "" {
		noThink := ollama.ThinkValue{Value: false}
		keepAlive := 30 * time.Minute

		chatModel, err = ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
			BaseURL:   "http://localhost:11434",
			Model:     cfg.OllamaModel,
			Timeout:   120 * time.Second,
			Thinking:  &noThink,
			KeepAlive: &keepAlive,
		})
	} else {
		chatModel, err = deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
			APIKey: cfg.ModelApiKey,
			Model:  cfg.ModelName,
		})
	}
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
