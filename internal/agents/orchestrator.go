package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/workshop/course-search-platform/internal/embeddings"
)

// IntentType classifies the user's query intent.
type IntentType string

const (
	IntentCourseSearch    IntentType = "course_search"
	IntentLearningPath    IntentType = "learning_path"
	IntentGeneral         IntentType = "general"
)

// ChatRequest is the input to the orchestrator.
type ChatRequest struct {
	Query    string `json:"query"`
	UserID   int    `json:"user_id,omitempty"`
	Username string `json:"username,omitempty"`
}

// ChatResponse is the orchestrator's output.
type ChatResponse struct {
	Answer string     `json:"answer"`
	Intent IntentType `json:"intent"`
}

// Orchestrator routes queries to the appropriate specialised agent.
type Orchestrator struct {
	courseAgent       *CourseAgent
	learningPathAgent *LearningPathAgent
	embClient         *embeddings.Client
}

// NewOrchestrator creates both agents and the orchestrator.
func NewOrchestrator(embClient *embeddings.Client, mcpServerURL string) (*Orchestrator, error) {
	courseAgent, err := NewCourseAgent(embClient, mcpServerURL)
	if err != nil {
		return nil, fmt.Errorf("init course agent: %w", err)
	}

	lpAgent, err := NewLearningPathAgent(embClient, mcpServerURL)
	if err != nil {
		courseAgent.Close()
		return nil, fmt.Errorf("init learning path agent: %w", err)
	}

	return &Orchestrator{
		courseAgent:       courseAgent,
		learningPathAgent: lpAgent,
		embClient:         embClient,
	}, nil
}

// Chat routes the query to the best-fit agent and returns the response.
func (o *Orchestrator) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	intent := detectIntent(req.Query)

	var answer string
	var err error

	switch intent {
	case IntentLearningPath:
		answer, err = o.learningPathAgent.Recommend(ctx, req.Query)
	default:
		// Both course search and general queries go to the course agent
		// (it has all tools available including learning path search)
		answer, err = o.courseAgent.Answer(ctx, req.Query)
	}

	if err != nil {
		return nil, fmt.Errorf("agent error: %w", err)
	}

	return &ChatResponse{
		Answer: answer,
		Intent: intent,
	}, nil
}

// Close releases all agent resources.
func (o *Orchestrator) Close() {
	o.courseAgent.Close()
	o.learningPathAgent.Close()
}

// detectIntent classifies a query by simple keyword heuristics.
// In production this would be a lightweight classifier or LLM call.
func detectIntent(query string) IntentType {
	lower := strings.ToLower(query)

	learningPathKeywords := []string{
		"learning path", "roadmap", "how to become", "career path",
		"journey to", "step by step", "where do i start", "what order",
		"sequence", "curriculum", "syllabus",
	}
	for _, kw := range learningPathKeywords {
		if strings.Contains(lower, kw) {
			return IntentLearningPath
		}
	}

	return IntentCourseSearch
}
