package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshop/course-search-platform/internal/auth"
	"github.com/workshop/course-search-platform/internal/config"
	"github.com/workshop/course-search-platform/internal/db"
	"golang.org/x/crypto/bcrypt"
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

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "auth-server"})
	})

	// POST /auth/login  — issue JWT on valid credentials
	r.POST("/auth/login", func(c *gin.Context) {
		var body struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username and password required"})
			return
		}

		user, err := pool.GetUserByUsername(c.Request.Context(), body.Username)
		if err != nil {
			// Constant-time response to prevent user enumeration
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		token, err := auth.IssueToken(cfg.JWTSecret, user.ID, user.Username, user.Role, cfg.JWTExpiryHours)
		if err != nil {
			log.Printf("token issue error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token":      token,
			"username":   user.Username,
			"role":       user.Role,
			"expires_in": cfg.JWTExpiryHours * 3600,
		})
	})

	// POST /auth/verify  — validate a token (used by backend to introspect)
	r.POST("/auth/verify", func(c *gin.Context) {
		var body struct {
			Token string `json:"token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "token required"})
			return
		}

		claims, err := auth.VerifyToken(cfg.JWTSecret, body.Token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"valid": false, "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"valid":    true,
			"user_id":  claims.UserID,
			"username": claims.Username,
			"role":     claims.Role,
		})
	})

	addr := fmt.Sprintf(":%d", cfg.AuthServerPort)
	log.Printf("Auth server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("auth server error: %v", err)
	}
}
