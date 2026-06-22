package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/workshop/course-search-platform/internal/db"
)

// SearchLearningPathTool returns the MCP tool definition for search_learning_path.
func SearchLearningPathTool() mcp.Tool {
	return mcp.NewTool("search_learning_path",
		mcp.WithDescription("Search for structured learning paths. A learning path is an ordered sequence of courses designed to take a learner from beginner to expert in a particular skill area."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Topic or goal to find a learning path for (e.g. 'become an AI engineer', 'learn MCP development')"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum results to return (default: 3)"),
			mcp.DefaultNumber(3),
		),
	)
}

// SearchLearningPathHandler handles search_learning_path tool calls.
func SearchLearningPathHandler(pool *db.Pool) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, ok := req.Params.Arguments["query"].(string)
		if !ok || query == "" {
			return mcp.NewToolResultError("query parameter is required"), nil
		}

		limit := 3
		if l, ok := req.Params.Arguments["limit"].(float64); ok && l > 0 {
			limit = int(l)
			if limit > 10 {
				limit = 10
			}
		}

		paths, err := pool.SearchLearningPaths(ctx, query, limit)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("search failed: %v", err)), nil
		}

		if len(paths) == 0 {
			return mcp.NewToolResultText(`{"paths":[],"message":"No learning paths found matching your query."}`), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"paths": paths,
			"count": len(paths),
			"query": query,
		})
		if err != nil {
			return mcp.NewToolResultError("failed to serialize results"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}
