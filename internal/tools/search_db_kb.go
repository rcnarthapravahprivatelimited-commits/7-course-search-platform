package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/workshop/course-search-platform/internal/db"
)

// SearchDBKBTool returns the MCP tool definition for search_db_kb.
func SearchDBKBTool() mcp.Tool {
	return mcp.NewTool("search_db_kb",
		mcp.WithDescription("Search the structured knowledge base stored in PostgreSQL. Contains curated articles, FAQs, and documentation about MCP, AI, RAG, and platform topics."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Keyword or question to look up in the knowledge base (e.g. 'what is MCP?', 'HNSW vs IVFFlat')"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum articles to return (default: 5)"),
			mcp.DefaultNumber(5),
		),
	)
}

// SearchDBKBHandler handles search_db_kb tool calls.
func SearchDBKBHandler(pool *db.Pool) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, ok := req.Params.Arguments["query"].(string)
		if !ok || query == "" {
			return mcp.NewToolResultError("query parameter is required"), nil
		}

		limit := 5
		if l, ok := req.Params.Arguments["limit"].(float64); ok && l > 0 {
			limit = int(l)
			if limit > 20 {
				limit = 20
			}
		}

		articles, err := pool.SearchKB(ctx, query, limit)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("kb search failed: %v", err)), nil
		}

		if len(articles) == 0 {
			return mcp.NewToolResultText(`{"articles":[],"message":"No knowledge base articles found."}`), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"articles": articles,
			"count":    len(articles),
			"query":    query,
		})
		if err != nil {
			return mcp.NewToolResultError("failed to serialize results"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}
