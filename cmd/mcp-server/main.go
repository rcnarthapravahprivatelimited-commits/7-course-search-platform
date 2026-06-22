package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/mark3labs/mcp-go/server"
	"github.com/workshop/course-search-platform/internal/config"
	"github.com/workshop/course-search-platform/internal/db"
	"github.com/workshop/course-search-platform/internal/embeddings"
	"github.com/workshop/course-search-platform/internal/tools"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()

	pool, err := db.New(ctx, cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	embClient := embeddings.New(cfg)

	// ── Build MCP Server ──────────────────────────────────────────────────────
	s := server.NewMCPServer(
		"course-search-platform",
		"1.0.0",
	)

	// Register all 6 tools
	s.AddTool(tools.SearchCourseTool(), tools.SearchCourseHandler(pool))
	s.AddTool(tools.SearchLearningPathTool(), tools.SearchLearningPathHandler(pool))
	s.AddTool(tools.SearchDBKBTool(), tools.SearchDBKBHandler(pool))
	s.AddTool(tools.SearchFileKBTool(), tools.SearchFileKBHandler(cfg.DataDir))
	s.AddTool(tools.SearchRAGTool(), tools.SearchRAGHandler(pool, embClient))
	s.AddTool(tools.SearchGraphRAGTool(), tools.SearchGraphRAGHandler(pool, embClient))

	// ── HTTP Server with health endpoint ─────────────────────────────────────
	addr := fmt.Sprintf(":%d", cfg.MCPServerPort)
	baseURL := fmt.Sprintf("http://mcp-server:%d", cfg.MCPServerPort)

	sseServer := server.NewSSEServer(s, baseURL)

	// Run SSE server in background goroutine; expose health on a side mux
	errCh := make(chan error, 1)
	go func() {
		log.Printf("MCP SSE server listening on %s (SSE at /sse)", addr)
		errCh <- sseServer.Start(addr)
	}()

	// Tiny health HTTP server on sidecar port (used by Docker healthcheck)
	healthAddr := fmt.Sprintf(":%d", cfg.MCPServerPort+100) // e.g. 8180
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{"status":"ok","service":"mcp-server"}`)
		})
		if err := http.ListenAndServe(healthAddr, mux); err != nil {
			log.Printf("health server error: %v", err)
		}
	}()

	if err := <-errCh; err != nil {
		log.Fatalf("server error: %v", err)
	}
}

