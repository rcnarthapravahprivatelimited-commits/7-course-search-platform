package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/workshop/course-search-platform/internal/db"
)

// SearchCourseTool returns the MCP tool definition for search_course.
func SearchCourseTool() mcp.Tool {
	return mcp.NewTool("search_course",
		mcp.WithDescription("Search the course catalogue by keyword, topic, or tag. Returns matching courses with title, description, difficulty, and duration."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Natural language search query or keyword (e.g. 'machine learning', 'python for beginners')"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return (default: 5)"),
			mcp.DefaultNumber(5),
		),
	)
}

// SearchCourseHandler handles search_course tool calls.
func SearchCourseHandler(pool *db.Pool) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		courses, err := pool.SearchCourses(ctx, query, limit)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("search failed: %v", err)), nil
		}

		if len(courses) == 0 {
			return mcp.NewToolResultText(`{"courses":[],"message":"No courses found matching your query."}`), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"courses": courses,
			"count":   len(courses),
			"query":   query,
		})
		if err != nil {
			return mcp.NewToolResultError("failed to serialize results"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}
