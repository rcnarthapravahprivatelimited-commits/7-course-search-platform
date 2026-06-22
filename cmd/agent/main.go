package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshop/course-search-platform/internal/agents"
	"github.com/workshop/course-search-platform/internal/config"
	"github.com/workshop/course-search-platform/internal/embeddings"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	embClient := embeddings.New(cfg)

	log.Printf("Connecting to MCP server at %s ...", cfg.MCPServerURL)
	orch, err := agents.NewOrchestrator(embClient, cfg.MCPServerURL)
	if err != nil {
		log.Fatalf("orchestrator: %v", err)
	}
	defer orch.Close()
	log.Println("Agent orchestrator ready")

	// ── HTTP API ──────────────────────────────────────────────────────────────
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "agent"})
	})

	r.POST("/chat", func(c *gin.Context) {
		var req agents.ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil || req.Query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
			return
		}

		resp, err := orch.Chat(context.Background(), req)
		if err != nil {
			log.Printf("chat error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "agent processing failed"})
			return
		}
		c.JSON(http.StatusOK, resp)
	})

	addr := fmt.Sprintf(":%d", cfg.AgentPort)
	log.Printf("Agent service listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("agent server error: %v", err)
	}
}
