package api

import (
	"agent-obselvable/internal/trace"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type askRequest struct {
	Q string `json:"q"`
}

type askResponse struct {
	Answer    string           `json:"answer"`
	ToolCalls []trace.ToolCall `json:"tool_calls"`
	Duration  string           `json:"duration"`
	LatencyMs int64            `json:"latency_ms"`
}

// Handler возвращает HTTP-обработчик агента: POST /ask.
func Handler(agent *react.Agent) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ask", func(w http.ResponseWriter, r *http.Request) {
		var req askRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Q == "" {
			http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
			return
		}

		ctx, trail := trace.WithTrail(r.Context())
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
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
			ToolCalls: *trail,
			Duration:  time.Since(start).String(),
			LatencyMs: time.Since(start).Milliseconds(),
		})
	})
	return mux
}
