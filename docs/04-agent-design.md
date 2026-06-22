# Agent Design

## Overview

The AI layer consists of two specialised ReAct agents coordinated by an Orchestrator.
All agents connect to the MCP server over SSE and use Azure OpenAI GPT-4o for reasoning.

```
User query
    │
    ▼
Orchestrator.Chat()
    │
    ├── detectIntent() ──► "learning path" keywords? ──► LearningPathAgent.Recommend()
    │
    └── everything else ──────────────────────────────► CourseAgent.Answer()
                                                              │
                                                              ▼
                                                       ReActAgent.Run()
                                                       ┌─────────────┐
                                                       │  iteration  │
                                                       │  ≤ 8        │
                                                       │  GPT-4o     │
                                                       │  + tools    │
                                                       └─────────────┘
```

---

## Intent Detection

`detectIntent()` in `internal/agents/orchestrator.go` classifies queries by keyword matching against a fixed list. No LLM call is made for routing.

**Learning Path keywords** (routes to `LearningPathAgent`):

| Keyword | Example query |
|---------|---------------|
| `learning path` | "what learning path should I follow for ML?" |
| `roadmap` | "give me a roadmap to become an AI engineer" |
| `how to become` | "how to become a data scientist" |
| `career path` | "career path for NLP engineer" |
| `journey to` | "journey to mastering LLMs" |
| `step by step` | "step by step guide to GenAI" |
| `where do i start` | "where do I start with Python?" |
| `what order` | "what order should I take these courses?" |
| `sequence` | "what's the correct sequence?" |
| `curriculum` | "show me a curriculum" |
| `syllabus` | "course syllabus for AI" |

All other queries → `CourseAgent`.

> **Note:** The Course Agent also has access to `search_learning_path`, so it can answer learning path questions using tools if intent detection misclassifies. The Learning Path Agent is simply given a more focused system prompt.

---

## System Prompts

### Course Agent (`internal/agents/course_agent.go`)

```
You are the Course Search Agent for an AI/ML learning platform.
Your job is to help learners discover the right courses based on their goals,
interests, and current skill level.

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
- Format your responses clearly with course names in bold when listing recommendations
```

**Tools available to Course Agent:** `search_course`, `search_db_kb`, `search_rag`, `search_graph_rag`

---

### Learning Path Agent (`internal/agents/learning_path_agent.go`)

```
You are the Learning Path Agent for an AI/ML learning platform.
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
- Explain WHY each course is included in the sequence
```

**Tools available to Learning Path Agent:** `search_learning_path`, `search_course`, `search_graph_rag`, `search_rag`

---

## ReAct Loop (`internal/agents/react_agent.go`)

### Algorithm

```
messages = [system_prompt, user_query]

for i in 0..maxIterations:          // maxIterations = 8
    response = GPT-4o ChatCompletion(messages, tools)
    messages.append(response.message)

    if finish_reason == "stop" or no tool_calls:
        return response.message.content   // ✅ final answer

    for each tool_call in response.tool_calls:
        result = callMCPTool(tool_call.name, tool_call.arguments)
        messages.append({role: "tool", content: result, tool_call_id: ...})

return "max iterations reached"          // fallback
```

### MCP Tool Dispatch

Each tool call is executed via `mcp.CallToolRequest` over the SSE connection:

```go
var req mcp.CallToolRequest
req.Params.Name = toolName
req.Params.Arguments = args   // map[string]interface{}
result, err := mcpClient.CallTool(ctx, req)
```

On MCP error the agent receives `"[tool error: ...]"` as the tool result and continues reasoning.

### Tool Discovery

On startup, `NewReActAgent` calls `mcpClient.ListTools()` to discover all available tools and converts them to `openai.Tool` definitions. Agents never have hardcoded tool lists — if you add a new tool to the MCP server, agents pick it up on next restart.

---

## Extending the Agents

### Adding a new intent

Edit `detectIntent()` in `internal/agents/orchestrator.go`:

```go
myKeywords := []string{"compare", "versus", "vs"}
for _, kw := range myKeywords {
    if strings.Contains(lower, kw) {
        return IntentComparison   // new intent constant
    }
}
```

Then add a case in `Orchestrator.Chat()` and create a new agent with a focused system prompt.

### Modifying system prompts

Edit the `const` strings in `course_agent.go` / `learning_path_agent.go` and rebuild:

```bash
make restart-agent
```

Changes take effect immediately — no DB migration needed.

### Increasing max iterations

Change `maxIterations` in `internal/agents/react_agent.go`. Each extra iteration costs one GPT-4o call (~50–200 tokens input, ~200–500 tokens output). Diminishing returns kick in beyond 10 iterations.
