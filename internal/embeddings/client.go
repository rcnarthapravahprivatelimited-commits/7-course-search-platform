package embeddings

import (
	"context"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
	"github.com/workshop/course-search-platform/internal/config"
)

// Client wraps the Azure OpenAI SDK for embedding and chat operations.
type Client struct {
	ai  *openai.Client
	cfg *config.Config
}

// New creates an Azure OpenAI client.
func New(cfg *config.Config) *Client {
	azCfg := openai.DefaultAzureConfig(cfg.AzureOpenAIKey, cfg.AzureOpenAIEndpoint)
	azCfg.APIVersion = cfg.AzureOpenAIAPIVersion
	return &Client{
		ai:  openai.NewClientWithConfig(azCfg),
		cfg: cfg,
	}
}

// Embed generates embeddings for a batch of texts.
// Returns one []float32 per input string.
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	resp, err := c.ai.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(c.cfg.AzureOpenAIEmbeddingDeployment),
		Input: texts,
	})
	if err != nil {
		return nil, fmt.Errorf("azure embeddings: %w", err)
	}

	out := make([][]float32, len(resp.Data))
	for i, d := range resp.Data {
		out[i] = d.Embedding
	}
	return out, nil
}

// EmbedOne is a convenience wrapper for a single string.
func (c *Client) EmbedOne(ctx context.Context, text string) ([]float32, error) {
	results, err := c.Embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return results[0], nil
}

// ChatMessage mirrors openai.ChatCompletionMessage for convenience.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Chat sends a conversation to Azure OpenAI GPT and returns the reply.
func (c *Client) Chat(ctx context.Context, messages []ChatMessage) (string, error) {
	var msgs []openai.ChatCompletionMessage
	for _, m := range messages {
		msgs = append(msgs, openai.ChatCompletionMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	resp, err := c.ai.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:    c.cfg.AzureOpenAIChatDeployment,
		Messages: msgs,
	})
	if err != nil {
		return "", fmt.Errorf("azure chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned")
	}
	return resp.Choices[0].Message.Content, nil
}

// ChatWithTools sends messages with function tool definitions and returns the
// full response object so the caller can detect tool calls.
func (c *Client) ChatWithTools(
	ctx context.Context,
	messages []openai.ChatCompletionMessage,
	tools []openai.Tool,
) (*openai.ChatCompletionResponse, error) {
	req := openai.ChatCompletionRequest{
		Model:    c.cfg.AzureOpenAIChatDeployment,
		Messages: messages,
	}
	if len(tools) > 0 {
		req.Tools = tools
	}

	resp, err := c.ai.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("azure chat with tools: %w", err)
	}
	return &resp, nil
}
