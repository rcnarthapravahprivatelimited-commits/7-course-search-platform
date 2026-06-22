package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// PostgreSQL
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string

	// Azure OpenAI
	AzureOpenAIEndpoint            string
	AzureOpenAIKey                 string
	AzureOpenAIAPIVersion          string
	AzureOpenAIChatDeployment      string
	AzureOpenAIEmbeddingDeployment string

	// JWT
	JWTSecret      string
	JWTExpiryHours int

	// Service URLs
	AuthServerURL string
	MCPServerURL string
	AgentURL     string

	// Service Ports
	AuthServerPort int
	MCPServerPort  int
	AgentPort      int
	BackendPort    int

	// Ingestion
	DataDir            string
	ChunkSize          int
	ChunkOverlap       int
	EmbeddingBatchSize int
}

func Load() (*Config, error) {
	// Load .env if it exists (silently skip in container)
	_ = godotenv.Load()

	cfg := &Config{
		PostgresHost:                   getEnv("POSTGRES_HOST", "localhost"),
		PostgresDB:                     getEnv("POSTGRES_DB", "course_search"),
		PostgresUser:                   getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword:               getEnv("POSTGRES_PASSWORD", "postgres123"),
		AzureOpenAIEndpoint:            getEnv("AZURE_OPENAI_ENDPOINT", ""),
		AzureOpenAIKey:                 getEnv("AZURE_OPENAI_API_KEY", ""),
		AzureOpenAIAPIVersion:          getEnv("AZURE_OPENAI_API_VERSION", "2025-01-01-preview"),
		AzureOpenAIChatDeployment:      getEnv("AZURE_OPENAI_CHAT_DEPLOYMENT", ""),
		AzureOpenAIEmbeddingDeployment: getEnv("AZURE_OPENAI_EMBEDDING_DEPLOYMENT", ""),
		JWTSecret:                      getEnv("JWT_SECRET", ""),
		AuthServerURL:                  getEnv("AUTH_SERVER_URL", "http://auth-server:8081"),
		MCPServerURL:                   getEnv("MCP_SERVER_URL", "http://localhost:8080"),
		AgentURL:                       getEnv("AGENT_URL", "http://localhost:8082"),
		DataDir:                        getEnv("DATA_DIR", "./data"),
	}

	var err error
	cfg.PostgresPort, err = strconv.Atoi(getEnv("POSTGRES_PORT", "5432"))
	if err != nil {
		return nil, fmt.Errorf("invalid POSTGRES_PORT: %w", err)
	}
	cfg.JWTExpiryHours, _ = strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	cfg.AuthServerPort, _ = strconv.Atoi(getEnv("AUTH_SERVER_PORT", "8081"))
	cfg.MCPServerPort, _ = strconv.Atoi(getEnv("MCP_SERVER_PORT", "8080"))
	cfg.AgentPort, _ = strconv.Atoi(getEnv("AGENT_PORT", "8082"))
	cfg.BackendPort, _ = strconv.Atoi(getEnv("BACKEND_PORT", "8083"))
	cfg.ChunkSize, _ = strconv.Atoi(getEnv("CHUNK_SIZE", "2048"))
	cfg.ChunkOverlap, _ = strconv.Atoi(getEnv("CHUNK_OVERLAP", "200"))
	cfg.EmbeddingBatchSize, _ = strconv.Atoi(getEnv("EMBEDDING_BATCH_SIZE", "10"))

	if cfg.AzureOpenAIEndpoint == "" || cfg.AzureOpenAIKey == "" {
		return nil, fmt.Errorf("AZURE_OPENAI_ENDPOINT and AZURE_OPENAI_API_KEY are required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=disable",
		c.PostgresHost, c.PostgresPort, c.PostgresDB, c.PostgresUser, c.PostgresPassword)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
