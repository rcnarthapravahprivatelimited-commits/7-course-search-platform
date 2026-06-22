package agents

import (
	"context"
	"fmt"

	"github.com/workshop/course-search-platform/internal/embeddings"
)

const learningPathAgentSystemPrompt = `You are the Learning Path Agent for an AI/ML learning platform.
Your speciality is creating personalised, structured learning journeys for students.

You have access to these tools:
- search_learning_path: Find pre-built learning paths
- search_course: Find individual courses
- search_graph_rag: Understand course prerequisite chains and relationships
- search_rag: Semantic search for broader context

Guidelines:
- Always retrieve actual learning path and course data using your tools before responding
- Recommend a realistic time commitment based on duration_hours from course data
- Present learning paths in a clear sequential order (Step 1, Step 2, ...)
- Acknowledge the learner's current skill level if they mention it
- Highlight estimated total duration for the entire path
- Explain WHY each course is included in the sequence`

// LearningPathAgent is a specialised ReAct agent for learning path recommendations.
type LearningPathAgent struct {
	react *ReActAgent
}

// NewLearningPathAgent creates a learning path agent connected to the MCP server.
func NewLearningPathAgent(embClient *embeddings.Client, mcpServerURL string) (*LearningPathAgent, error) {
	react, err := NewReActAgent(
		"learning-path-agent",
		learningPathAgentSystemPrompt,
		embClient,
		mcpServerURL,
	)
	if err != nil {
		return nil, fmt.Errorf("learning path agent init: %w", err)
	}
	return &LearningPathAgent{react: react}, nil
}

// Recommend processes a learning goal query and returns a structured path.
func (a *LearningPathAgent) Recommend(ctx context.Context, query string) (string, error) {
	return a.react.Run(ctx, query)
}

// Close releases the agent's MCP connection.
func (a *LearningPathAgent) Close() {
	a.react.Close()
}
