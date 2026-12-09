package main

import (
	"agent-obselvable/config"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// addArgs — параметры инструмента, теги задают JSON-схему для модели.
type addArgs struct {
	A int `json:"a" jsonschema:"required" jsonschema_description:"первое слагаемое"`
	B int `json:"b" jsonschema:"required" jsonschema_description:"второе слагаемое"`
}

func add(_ context.Context, in addArgs) (int, error) {
	return in.A + in.B, nil
}

// convVal сериализует произвольное значение в строку для атрибутов спана.
func convVal(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}

// spanKind — маппинг компонента Eino на тип спана OpenInference.
func spanKind(c components.Component) string {
	switch c {
	case components.ComponentOfChatModel:
		return "LLM"
	case components.ComponentOfTool:
		return "TOOL"
	default:
		return "CHAIN"
	}
}

// initTracer — стандартная инициализация OTel SDK с экспортом в Phoenix по gRPC.
func initTracer(ctx context.Context) (func(context.Context) error, error) {
	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint("localhost:4317"),
		otlptracegrpc.WithInsecure(), // Phoenix локальный — без TLS
	)
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx, resource.WithAttributes(
		semconv.ServiceName("min-react-agent"),
		attribute.String("openinference.project.name", "min-react-agent"),
	))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(res))
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

type askRequest struct {
	Q string `json:"q"`
}

type askResponse struct {
	Answer    string     `json:"answer"`
	ToolCalls []ToolCall `json:"tool_calls"`
	Duration  string     `json:"duration"`
}

type ToolCall struct {
	Name string `json:"name"`
	Args string `json:"args"` // JSON-строка с аргументами из CallbackInput
}

// trailKey — ключ для хранения траектории в context.Context запроса.
type trailKey struct{}

var mu sync.Mutex // защищает append в слайс конкретного запроса

// ctxTrail достаёт указатель на траекторию из контекста, если он там есть.
func ctxTrail(ctx context.Context) *[]ToolCall {
	if t, ok := ctx.Value(trailKey{}).(*[]ToolCall); ok {
		return t
	}
	return nil
}

func newTrajectoryHandler() callbacks.Handler {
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

// newOTelHandler — callback-хендлер Eino: каждый OnStart открывает спан,
// OnEnd/OnError закрывает. Спаны передаются через context.
func newOTelHandler() callbacks.Handler {
	tracer := otel.Tracer("eino-agent")
	return callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			attrs := []attribute.KeyValue{}
			if input != nil {
				attrs = append(attrs, attribute.String("input.value", convVal(input)))
			}
			name := "eino.unknown"
			if info != nil {
				name = fmt.Sprintf("eino.%s", info.Component)
			}
			if info != nil {
				attrs = append(attrs,
					attribute.String("eino.component", string(info.Component)),
					attribute.String("eino.type", info.Type),
					attribute.String("eino.name", name),
					attribute.String("openinference.span.kind", spanKind(info.Component)),
				)
			}
			ctx, span := tracer.Start(ctx, fmt.Sprintf("eino.%s", info.Component), trace.WithAttributes(attrs...))
			ctx = trace.ContextWithSpan(ctx, span)
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			if span := trace.SpanFromContext(ctx); span != nil {
				if output != nil {
					span.SetAttributes(attribute.String("output.value", convVal(output)))
				}
				span.SetStatus(codes.Ok, "")
				span.End()
			}
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			if span := trace.SpanFromContext(ctx); span != nil {
				span.SetAttributes(attribute.String("error", err.Error()))
				span.SetStatus(codes.Error, err.Error())
				span.End()
			}
			return ctx
		}).
		Build()
}
func serveAgent(agent *react.Agent) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ask", func(w http.ResponseWriter, r *http.Request) {
		var req askRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Q == "" {
			http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
			return
		}

		trail := []ToolCall{} // свой буфер на каждый запрос
		ctx, cancel := context.WithTimeout(
			context.WithValue(r.Context(), trailKey{}, &trail),
			30*time.Second,
		)
		defer cancel()
		start := time.Now()

		resp, err := agent.Generate(ctx, []*schema.Message{
			schema.SystemMessage("Ты — полезный ассистент. Для арифметики всегда используй инструмент add."),
			schema.UserMessage(req.Q),
		})
		if err != nil {
			http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(askResponse{
			Answer:    resp.Content,
			ToolCalls: trail,
			Duration:  time.Since(start).String(),
		})
	})
	http.ListenAndServe(":8080", mux)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config := config.Load()

	shutdown, err := initTracer(ctx)
	if err != nil {
		log.Fatalf("трейсер: %v", err)
	}
	defer shutdown(context.Background())

	// Глобальная регистрация: трейсится любой компонент, включая весь ReAct-цикл.
	callbacks.AppendGlobalHandlers(newOTelHandler())
	callbacks.AppendGlobalHandlers(newTrajectoryHandler())

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey: config.ModelApiKey,
		Model:  "deepseek-chat",
	})
	if err != nil {
		log.Fatalf("модель: %v", err)
	}

	addTool, err := utils.InferTool("add", "Складывает два целых числа", add)
	if err != nil {
		log.Fatalf("InferTool: %v", err)
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{addTool},
		},
		MaxStep: 10,
	})
	if err != nil {
		log.Fatalf("агент: %v", err)
	}

	go serveAgent(agent)
	fmt.Println("Ctrl+C  for exit")

	<-ctx.Done()
}
