package main

import (
	"agent-obselvable/config"
	agentpkg "agent-obselvable/internal/agent"
	"agent-obselvable/internal/api"
	"agent-obselvable/internal/trace"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/cloudwego/eino/callbacks"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	shutdown, err := trace.InitTracer(ctx)
	if err != nil {
		log.Fatalf("трейсер: %v", err)
	}
	defer shutdown(context.Background())

	// Глобальная регистрация: трейсится любой компонент, включая весь ReAct-цикл.
	callbacks.AppendGlobalHandlers(trace.NewOTelHandler())
	callbacks.AppendGlobalHandlers(trace.NewTrajectoryHandler())

	agent, err := agentpkg.New(ctx, cfg)
	if err != nil {
		log.Fatalf("агент: %v", err)
	}

	go func() {
		log.Fatal(http.ListenAndServe(":8080", api.Handler(agent)))
	}()
	fmt.Println("Ctrl+C for exit")

	<-ctx.Done()
}
