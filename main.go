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

	addr := fmt.Sprintf(":%d", cfg.Port)
	go func() {
		log.Printf("listening on %s", addr)
		if err := http.ListenAndServe(addr, api.Handler(agent)); err != nil {
			log.Fatalf("сервер: %v", err)
		}
	}()
	fmt.Println("Ctrl+C for exit")

	<-ctx.Done()
}
