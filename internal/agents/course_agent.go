package agents

import (
	"context"
	"fmt"

	"github.com/workshop/course-search-platform/internal/embeddings"
)

const courseAgentSystemPrompt = `You are the Course Search Agent for an AI/ML learning platform.
Your job is to help learners discover the right courses based on their goals, interests, and current skill level.

You have access to these tools:
- search_course: Find courses by keyword or topic
- search_db_kb: Look up platform documentation and articles
- search_rag: Semantic search when keyword search isn't enough
- search_graph_rag: Graph-based search for understanding course relationships

Guidelines:
- Always search before answering — do not rely on your training knowledge for course details
- Suggest specific courses with their titles, difficulty levels, and duration
- If asked about prerequisites, use search_graph_rag to traverse course relationships
- Be friendly and encouraging to learners
- Format your responses clearly with course names in bold when listing recommendations`

// CourseAgent is a specialised ReAct agent for course discovery.
type CourseAgent struct {
	react *ReActAgent
}

// NewCourseAgent creates a course agent connected to the MCP server.
func NewCourseAgent(embClient *embeddings.Client, mcpServerURL string) (*CourseAgent, error) {
	react, err := NewReActAgent(
		"course-agent",
		courseAgentSystemPrompt,
		embClient,
		mcpServerURL,
	)
	if err != nil {
		return nil, fmt.Errorf("course agent init: %w", err)
	}
	return &CourseAgent{react: react}, nil
}

// Answer processes a course-related query and returns a natural language answer.
func (a *CourseAgent) Answer(ctx context.Context, query string) (string, error) {
	return a.react.Run(ctx, query)
}

// Close releases the agent's MCP connection.
func (a *CourseAgent) Close() {
	a.react.Close()
}
