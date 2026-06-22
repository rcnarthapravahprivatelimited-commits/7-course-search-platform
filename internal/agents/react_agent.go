package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	openai "github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
	"github.com/workshop/course-search-platform/internal/embeddings"
)

const maxIterations = 8

// ReActAgent implements the ReAct (Reasoning + Acting) loop against an MCP server.
type ReActAgent struct {
	name       string
	systemPrompt string
	embClient  *embeddings.Client
	mcpClient  *client.SSEMCPClient
	tools      []openai.Tool
}

// NewReActAgent creates an agent and discovers tools from the MCP server.
func NewReActAgent(
	name, systemPrompt string,
	embClient *embeddings.Client,
	mcpServerURL string,
) (*ReActAgent, error) {
	mcpClient, err := client.NewSSEMCPClient(mcpServerURL + "/sse")
	if err != nil {
		return nil, fmt.Errorf("create mcp client: %w", err)
	}

	ctx := context.Background()
	if err := mcpClient.Start(ctx); err != nil {
		return nil, fmt.Errorf("start mcp client: %w", err)
	}

	var initReq mcp.InitializeRequest
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{
		Name:    name,
		Version: "1.0.0",
	}
	_, err = mcpClient.Initialize(ctx, initReq)
	if err != nil {
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}

	// Discover tools from the MCP server
	toolsResult, err := mcpClient.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list mcp tools: %w", err)
	}

	oaiTools := mcpToolsToOpenAI(toolsResult.Tools)
	log.Printf("[%s] discovered %d MCP tools", name, len(oaiTools))

	return &ReActAgent{
		name:         name,
		systemPrompt: systemPrompt,
		embClient:    embClient,
		mcpClient:    mcpClient,
		tools:        oaiTools,
	}, nil
}

// Run executes the ReAct loop for a user query and returns the final answer.
func (a *ReActAgent) Run(ctx context.Context, userQuery string) (string, error) {
	messages := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: a.systemPrompt},
		{Role: openai.ChatMessageRoleUser, Content: userQuery},
	}

	for i := 0; i < maxIterations; i++ {
		resp, err := a.embClient.ChatWithTools(ctx, messages, a.tools)
		if err != nil {
			return "", fmt.Errorf("chat error (iter %d): %w", i, err)
		}

		choice := resp.Choices[0]
		messages = append(messages, choice.Message)

		// No tool calls → final answer
		if choice.FinishReason == openai.FinishReasonStop || len(choice.Message.ToolCalls) == 0 {
			return choice.Message.Content, nil
		}

		// Execute each tool call via MCP
		for _, tc := range choice.Message.ToolCalls {
			result := a.callMCPTool(ctx, tc.Function.Name, tc.Function.Arguments)
			messages = append(messages, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Content:    result,
				ToolCallID: tc.ID,
			})
		}
	}

	return "Maximum reasoning iterations reached. Please refine your query.", nil
}

// callMCPTool invokes a tool on the MCP server and returns the result as a string.
func (a *ReActAgent) callMCPTool(ctx context.Context, toolName, argsJSON string) string {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return fmt.Sprintf(`{"error":"invalid tool arguments: %v"}`, err)
	}

	var req mcp.CallToolRequest
	req.Params.Name = toolName
	req.Params.Arguments = args

	result, err := a.mcpClient.CallTool(ctx, req)
	if err != nil {
		return fmt.Sprintf(`{"error":"tool call failed: %v"}`, err)
	}

	// Flatten content blocks into a single string
	var parts []string
	for _, block := range result.Content {
		switch b := block.(type) {
		case mcp.TextContent:
			parts = append(parts, b.Text)
		default:
			data, _ := json.Marshal(b)
			parts = append(parts, string(data))
		}
	}
	if len(parts) == 0 {
		return `{"result":"empty"}`
	}
	return parts[0]
}

// Close releases the MCP client connection.
func (a *ReActAgent) Close() {
	a.mcpClient.Close()
}

// ─── Schema Conversion Helpers ─────────────────────────────────────────────────

// mcpToolsToOpenAI converts MCP tool definitions into OpenAI function tool format.
func mcpToolsToOpenAI(mcpTools []mcp.Tool) []openai.Tool {
	var tools []openai.Tool
	for _, t := range mcpTools {
		schemaBytes, err := json.Marshal(t.InputSchema)
		if err != nil {
			continue
		}
		var params jsonschema.Definition
		if err := json.Unmarshal(schemaBytes, &params); err != nil {
			params = jsonschema.Definition{Type: jsonschema.Object}
		}

		tools = append(tools, openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  params,
			},
		})
	}
	return tools
}
