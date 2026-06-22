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

// SearchGraphRAGTool returns the MCP tool definition for search_graph_rag.
func SearchGraphRAGTool() mcp.Tool {
	return mcp.NewTool("search_graph_rag",
		mcp.WithDescription("Graph-enhanced RAG search. Finds semantically relevant courses then traverses the knowledge graph (prerequisites, related topics, learning paths) to build a richer context. Best for questions like 'What do I need to learn before X?' or 'What topics are connected to Y?'"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Natural language question involving course relationships or learning sequences (e.g. 'What should I learn before Advanced MCP?')"),
		),
		mcp.WithNumber("seed_limit",
			mcp.Description("Number of seed courses found by vector search before graph expansion (default: 3)"),
			mcp.DefaultNumber(3),
		),
		mcp.WithNumber("depth",
			mcp.Description("Graph traversal depth: 1=direct neighbours, 2=neighbours of neighbours (default: 2)"),
			mcp.DefaultNumber(2),
		),
	)
}

// SearchGraphRAGHandler handles search_graph_rag tool calls.
//
// Algorithm:
//  1. Embed the user query.
//  2. Find top-k seed courses by cosine similarity (vector search).
//  3. Traverse the course graph (prerequisites + related edges) up to `depth`.
//  4. Build a rich narrative context from all retrieved nodes.
//  5. Synthesise a final answer with GPT-4o.
func SearchGraphRAGHandler(pool *db.Pool, embClient *embeddings.Client) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, ok := req.Params.Arguments["query"].(string)
		if !ok || query == "" {
			return mcp.NewToolResultError("query parameter is required"), nil
		}

		seedLimit := 3
		if sl, ok := req.Params.Arguments["seed_limit"].(float64); ok && sl > 0 {
			seedLimit = int(sl)
			if seedLimit > 10 {
				seedLimit = 10
			}
		}

		depth := 2
		if d, ok := req.Params.Arguments["depth"].(float64); ok && d > 0 {
			depth = int(d)
			if depth > 3 {
				depth = 3
			}
		}

		// Step 1: embed query
		queryEmb, err := embClient.EmbedOne(ctx, query)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("embedding failed: %v", err)), nil
		}

		// Step 2 + 3: vector seeds + graph traversal (single query)
		nodes, err := pool.GraphRAGSearch(ctx, queryEmb, seedLimit, depth)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("graph search failed: %v", err)), nil
		}

		if len(nodes) == 0 {
			return mcp.NewToolResultText(`{"answer":"No relevant courses found in the knowledge graph.","graph":[]}`), nil
		}

		// Step 4: build rich context
		context := buildGraphContext(nodes)

		// Step 5: synthesise with GPT-4o
		answer, err := embClient.Chat(ctx, []embeddings.ChatMessage{
			{
				Role: "system",
				Content: `You are an expert learning advisor. 
Using the course relationship graph provided, answer the user's question.
When explaining learning sequences, be specific about course names and their relationships.
Format your answer with clear sections: recommended order, prerequisites, and related topics.`,
			},
			{
				Role:    "user",
				Content: fmt.Sprintf("Knowledge Graph Context:\n%s\n\nQuestion: %s", context, query),
			},
		})
		if err != nil {
			out, _ := json.Marshal(map[string]interface{}{
				"answer": "Graph traversal complete but synthesis failed. See raw graph data.",
				"graph":  nodes,
			})
			return mcp.NewToolResultText(string(out)), nil
		}

		out, err := json.Marshal(map[string]interface{}{
			"answer":    answer,
			"graph":     nodes,
			"nodes_explored": len(nodes),
			"query":     query,
		})
		if err != nil {
			return mcp.NewToolResultError("serialization error"), nil
		}
		return mcp.NewToolResultText(string(out)), nil
	}
}

// buildGraphContext converts graph nodes into a human-readable narrative.
func buildGraphContext(nodes []db.GraphNode) string {
	var sb strings.Builder
	sb.WriteString("Course Knowledge Graph:\n")

	seeds := make([]db.GraphNode, 0)
	neighbours := make([]db.GraphNode, 0)

	for _, n := range nodes {
		if n.Depth == 0 {
			seeds = append(seeds, n)
		} else {
			neighbours = append(neighbours, n)
		}
	}

	sb.WriteString("\n[Directly Relevant Courses]\n")
	for _, n := range seeds {
		fmt.Fprintf(&sb, "• %s: %s\n", n.Title, n.Description)
	}

	if len(neighbours) > 0 {
		sb.WriteString("\n[Related Courses (via graph relationships)]\n")
		for _, n := range neighbours {
			fmt.Fprintf(&sb, "• %s (depth=%d, relation=%s): %s\n",
				n.Title, n.Depth, n.Relation, n.Description)
		}
	}

	return sb.String()
}
