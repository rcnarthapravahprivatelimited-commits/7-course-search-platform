package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// FileKBResult represents one matched file chunk.
type FileKBResult struct {
	FilePath string `json:"file_path"`
	Excerpt  string `json:"excerpt"`
	Score    int    `json:"score"` // match count (simple scoring)
}

// SearchFileKBTool returns the MCP tool definition for search_file_kb.
func SearchFileKBTool() mcp.Tool {
	return mcp.NewTool("search_file_kb",
		mcp.WithDescription("Search the file-system knowledge base (markdown .md and plain text .txt files in the /data directory). Useful for finding documentation, README files, and course notes."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Keyword or phrase to search for in the file knowledge base"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum file snippets to return (default: 5)"),
			mcp.DefaultNumber(5),
		),
	)
}

// SearchFileKBHandler handles search_file_kb tool calls.
// Performs a simple full-text grep across the /data directory.
// The ingestion pipeline also indexes these files into pgvector for semantic
// search via search_rag — this tool provides lexical fallback.
func SearchFileKBHandler(dataDir string) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

		queryLower := strings.ToLower(query)
		terms := strings.Fields(queryLower)

		var results []FileKBResult

		walkErr := filepath.WalkDir(dataDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".md" && ext != ".txt" {
				return nil
			}

			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return nil
			}

			content := string(data)
			contentLower := strings.ToLower(content)

			score := 0
			for _, term := range terms {
				score += strings.Count(contentLower, term)
			}

			if score == 0 {
				return nil
			}

			// Extract a short excerpt around the first match
			excerpt := extractExcerpt(content, terms[0], 300)
			relPath, _ := filepath.Rel(dataDir, path)

			results = append(results, FileKBResult{
				FilePath: relPath,
				Excerpt:  excerpt,
				Score:    score,
			})
			return nil
		})

		if walkErr != nil {
			return mcp.NewToolResultError(fmt.Sprintf("file search error: %v", walkErr)), nil
		}

		// Sort by score descending (insertion-sort for small slices)
		for i := 1; i < len(results); i++ {
			for j := i; j > 0 && results[j].Score > results[j-1].Score; j-- {
				results[j], results[j-1] = results[j-1], results[j]
			}
		}
		if len(results) > limit {
			results = results[:limit]
		}

		if len(results) == 0 {
			return mcp.NewToolResultText(`{"files":[],"message":"No matching files found."}`), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"files": results,
			"count": len(results),
			"query": query,
		})
		if err != nil {
			return mcp.NewToolResultError("serialization error"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}

// extractExcerpt returns up to maxLen characters around the first occurrence of term.
func extractExcerpt(text, term string, maxLen int) string {
	lower := strings.ToLower(text)
	idx := strings.Index(lower, strings.ToLower(term))
	if idx < 0 {
		if len(text) > maxLen {
			return text[:maxLen] + "..."
		}
		return text
	}
	start := idx - 100
	if start < 0 {
		start = 0
	}
	end := start + maxLen
	if end > len(text) {
		end = len(text)
	}
	excerpt := text[start:end]
	if start > 0 {
		excerpt = "..." + excerpt
	}
	if end < len(text) {
		excerpt += "..."
	}
	return excerpt
}
