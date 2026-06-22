package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/workshop/course-search-platform/internal/auth"
	"github.com/workshop/course-search-platform/internal/config"
	"github.com/workshop/course-search-platform/internal/db"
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

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// CORS for React dev server
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "backend"})
	})

	// ── Public: Auth endpoints (proxy to auth-server) ─────────────────────────
	r.POST("/api/auth/login", proxyToAuthServer(cfg.AuthServerURL+"/auth/login"))

	// ── Protected endpoints (require JWT) ─────────────────────────────────────
	protected := r.Group("/api")
	protected.Use(auth.Middleware(cfg.JWTSecret))
	{
		// Chat — forwards to agent
		protected.POST("/chat", func(c *gin.Context) {
			var body struct {
				Query string `json:"query" binding:"required"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
				return
			}

			claims := auth.GetClaims(c)
			agentReq := map[string]interface{}{
				"query":    body.Query,
				"user_id":  claims.UserID,
				"username": claims.Username,
			}

			resp, err := callAgent(cfg.AgentURL+"/chat", agentReq)
			if err != nil {
				log.Printf("agent call error: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "agent unavailable"})
				return
			}
			c.Data(http.StatusOK, "application/json", resp)
		})

		// Courses
		protected.GET("/courses", func(c *gin.Context) {
			courses, err := pool.ListCourses(c.Request.Context(), 50, 0)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"courses": courses})
		})

		protected.GET("/courses/:id", func(c *gin.Context) {
			var id int
			if _, err := fmt.Sscan(c.Param("id"), &id); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
				return
			}
			course, err := pool.GetCourse(c.Request.Context(), id)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "course not found"})
				return
			}
			c.JSON(http.StatusOK, course)
		})

		// Learning paths
		protected.GET("/learning-paths", func(c *gin.Context) {
			paths, err := pool.ListLearningPaths(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"paths": paths})
		})

		// Knowledge base
		protected.GET("/kb", func(c *gin.Context) {
			articles, err := pool.ListKBArticles(c.Request.Context())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"articles": articles})
		})
	}

	addr := fmt.Sprintf(":%d", cfg.BackendPort)
	log.Printf("Backend API listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("backend error: %v", err)
	}
}

// callAgent makes a POST request to the agent service.
func callAgent(url string, body interface{}) ([]byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post(url, "application/json", strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var buf []byte
	buf = make([]byte, 0, 4096)
	tmp := make([]byte, 512)
	for {
		n, readErr := resp.Body.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if readErr != nil {
			break
		}
	}
	return buf, nil
}

// proxyToAuthServer forwards a request body to an upstream URL.
func proxyToAuthServer(targetURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		data, err := json.Marshal(body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "serialization error"})
			return
		}

		resp, err := http.Post(targetURL, "application/json", strings.NewReader(string(data)))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "auth service unavailable"})
			return
		}
		defer resp.Body.Close()

		var buf []byte
		buf = make([]byte, 0, 1024)
		tmp := make([]byte, 512)
		for {
			n, readErr := resp.Body.Read(tmp)
			buf = append(buf, tmp[:n]...)
			if readErr != nil {
				break
			}
		}
		c.Data(resp.StatusCode, "application/json", buf)
	}
}
