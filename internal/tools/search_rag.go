package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/workshop/course-search-platform/internal/db"
	"github.com/workshop/course-search-platform/internal/embeddings"
)

// SearchRAGTool returns the MCP tool definition for search_rag.
func SearchRAGTool() mcp.Tool {
	return mcp.NewTool("search_rag",
		mcp.WithDescription("Semantic vector search across all indexed content (courses, knowledge base articles, and files). Finds semantically similar content even when exact keywords don't match. Returns an AI-synthesised answer plus the source chunks used."),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Natural language question or topic (e.g. 'how do I build an AI agent that can search the web?')"),
		),
		mcp.WithString("source",
			mcp.Description("Filter results to a specific source: 'courses', 'kb', 'files', or 'all' (default: 'all')"),
			mcp.DefaultString("all"),
		),
		mcp.WithNumber("top_k",
			mcp.Description("Number of chunks to retrieve before synthesis (default: 5)"),
			mcp.DefaultNumber(5),
		),
	)
}

// SearchRAGHandler handles search_rag tool calls.
// Embeds the query, retrieves top-k chunks by cosine similarity, then asks
// GPT-4o to synthesise an answer from the retrieved context.
func SearchRAGHandler(pool *db.Pool, embClient *embeddings.Client) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, ok := req.Params.Arguments["query"].(string)
		if !ok || query == "" {
			return mcp.NewToolResultError("query parameter is required"), nil
		}

		source := "all"
		if s, ok := req.Params.Arguments["source"].(string); ok && s != "" {
			source = s
		}

		topK := 5
		if k, ok := req.Params.Arguments["top_k"].(float64); ok && k > 0 {
			topK = int(k)
			if topK > 15 {
				topK = 15
			}
		}

		// Step 1: embed the query
		queryEmb, err := embClient.EmbedOne(ctx, query)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("embedding failed: %v", err)), nil
		}

		// Step 2: retrieve relevant chunks
		var allResults []db.SearchResult

		if source == "all" || source == "courses" {
			res, err := pool.VectorSearchCourses(ctx, queryEmb, topK)
			if err == nil {
				allResults = append(allResults, res...)
			}
		}
		if source == "all" || source == "kb" {
			res, err := pool.VectorSearchKB(ctx, queryEmb, topK)
			if err == nil {
				allResults = append(allResults, res...)
			}
		}
		if source == "all" || source == "files" {
			res, err := pool.VectorSearchFiles(ctx, queryEmb, topK)
			if err == nil {
				allResults = append(allResults, res...)
			}
		}

		if len(allResults) == 0 {
			return mcp.NewToolResultText(`{"answer":"No relevant content found in the knowledge base.","sources":[]}`), nil
		}

		// Step 3: build context for LLM
		contextStr := buildRAGContext(allResults, topK)

		// Step 4: synthesise answer with GPT-4o
		answer, err := embClient.Chat(ctx, []embeddings.ChatMessage{
			{
				Role: "system",
				Content: `You are a helpful course search assistant. 
Answer the user's question based ONLY on the provided context. 
Be concise and factual. If the context does not contain enough information, say so.
Format your response clearly.`,
			},
			{
				Role:    "user",
				Content: fmt.Sprintf("Context:\n%s\n\nQuestion: %s", contextStr, query),
			},
		})
		if err != nil {
			// Return raw results if GPT call fails
			out, _ := json.Marshal(map[string]interface{}{
				"answer":  "Unable to synthesise answer. Raw results returned.",
				"sources": allResults,
			})
			return mcp.NewToolResultText(string(out)), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"answer":  answer,
			"sources": allResults,
			"query":   query,
		})
		if err != nil {
			return mcp.NewToolResultError("serialization error"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}

func buildRAGContext(results []db.SearchResult, maxChunks int) string {
	var sb strings.Builder
	for i, r := range results {
		if i >= maxChunks {
			break
		}
		fmt.Fprintf(&sb, "[%d] Source: %s | Title: %s\n%s\n\n", i+1, r.Source, r.Title, r.Content)
	}
	return sb.String()
}
