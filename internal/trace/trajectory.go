package trace

import (
	"context"
	"sync"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
)

// ToolCall — одна запись траектории: имя инструмента и его аргументы.
type ToolCall struct {
	Name string `json:"name"`
	Args string `json:"args"` // JSON-строка с аргументами из CallbackInput
}

// trailKey — ключ для хранения траектории в context.Context запроса.
type trailKey struct{}

var mu sync.Mutex // защищает append в слайс конкретного запроса

// WithTrail создаёт буфер траектории и возвращает контекст с ним и указатель на него.
func WithTrail(ctx context.Context) (context.Context, *[]ToolCall) {
	trail := []ToolCall{}
	return context.WithValue(ctx, trailKey{}, &trail), &trail
}

// ctxTrail достаёт указатель на траекторию из контекста, если он там есть.
func ctxTrail(ctx context.Context) *[]ToolCall {
	if t, ok := ctx.Value(trailKey{}).(*[]ToolCall); ok {
		return t
	}
	return nil
}

// NewTrajectoryHandler — callback-хендлер Eino, собирающий траекторию вызовов инструментов.
func NewTrajectoryHandler() callbacks.Handler {
	return callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			if info != nil && string(info.Component) == "Tool" {
				args := ""
				if ci := tool.ConvCallbackInput(input); ci != nil {
					args = ci.ArgumentsInJSON
				}
				if t := ctxTrail(ctx); t != nil {
					mu.Lock()
					*t = append(*t, ToolCall{Name: info.Name, Args: args})
					mu.Unlock()
				}
			}
			return ctx
		}).
		Build()
}
