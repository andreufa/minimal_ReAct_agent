package trace

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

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

// InitTracer — стандартная инициализация OTel SDK с экспортом в Phoenix по gRPC.
func InitTracer(ctx context.Context) (func(context.Context) error, error) {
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

// NewOTelHandler — callback-хендлер Eino: каждый OnStart открывает спан,
// OnEnd/OnError закрывает. Спаны передаются через context.
func NewOTelHandler() callbacks.Handler {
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
			ctx, span := tracer.Start(ctx, fmt.Sprintf("eino.%s", info.Component), oteltrace.WithAttributes(attrs...))
			ctx = oteltrace.ContextWithSpan(ctx, span)
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			if span := oteltrace.SpanFromContext(ctx); span != nil {
				if output != nil {
					span.SetAttributes(attribute.String("output.value", convVal(output)))
				}
				span.SetStatus(codes.Ok, "")
				span.End()
			}
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			if span := oteltrace.SpanFromContext(ctx); span != nil {
				span.SetAttributes(attribute.String("error", err.Error()))
				span.SetStatus(codes.Error, err.Error())
				span.End()
			}
			return ctx
		}).
		Build()
}
