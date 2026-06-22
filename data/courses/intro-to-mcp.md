# Introduction to Model Context Protocol (MCP)

## What is MCP?

The **Model Context Protocol (MCP)** is an open standard that defines how AI language models communicate with external tools, data sources, and services. Think of it as a universal adapter for AI — instead of each AI system needing custom integrations with every tool, MCP provides a standardised interface that works across all AI hosts.

## The Problem MCP Solves

Before MCP, every AI application required custom code to connect to each external service. If you had 10 AI models and 20 tools, you needed 200 separate integrations. MCP reduces this to 20 server implementations and 10 client implementations — an **M×N problem becomes M+N**.

## Core Architecture

```
User → AI Host (MCP Client) ←→ MCP Server → External Service
```

### Key Components:

1. **MCP Host**: The AI application (Claude Desktop, Cursor, custom agent)
2. **MCP Client**: Protocol layer within the host that manages server connections
3. **MCP Server**: A service exposing capabilities via the MCP protocol
4. **Transport**: JSON-RPC 2.0 over stdio, SSE, or Streamable HTTP

## MCP Primitives

### Tools
Callable functions with typed parameters. The LLM decides when and how to call them.

```json
{
  "name": "search_course",
  "description": "Search the course catalogue",
  "inputSchema": {
    "type": "object",
    "properties": {
      "query": {"type": "string", "description": "Search query"},
      "limit": {"type": "number", "default": 5}
    },
    "required": ["query"]
  }
}
```

### Resources
URI-addressable read-only data. Clients can list and read resources.

```
resource://courses/list
resource://kb/article/42
```

### Prompts
Pre-defined, reusable prompt templates with optional arguments.

## Getting Started

### Prerequisites
- Go 1.22+ installed
- Docker and Docker Compose
- Azure OpenAI API access

### Quick Start

```bash
# Clone and enter the workshop
cd workshops/7-course-search-platform

# Copy environment file
cp .env.example .env
# Edit .env with your Azure OpenAI credentials

# Start all services
docker compose up --build

# Access the UI
open http://localhost:3000
```

## MCP in This Workshop

This platform implements **6 MCP tools**:

| Tool | Description |
|------|-------------|
| `search_course` | Keyword search over course catalogue |
| `search_learning_path` | Search for structured learning sequences |
| `search_db_kb` | Query the knowledge base in PostgreSQL |
| `search_file_kb` | Grep-based search over markdown/text files |
| `search_rag` | Semantic vector search with AI synthesis |
| `search_graph_rag` | Graph-traversal RAG for relationship queries |

## Key Concepts Demonstrated

- **ReAct Pattern**: Agent loops through Thought → Action → Observation
- **Vector Search**: pgvector HNSW index for approximate nearest neighbour
- **Graph RAG**: Recursive CTE traversal + vector seeds
- **OAuth 2.0**: JWT-based authentication with Bearer tokens
- **Multi-source ingestion**: Pipeline from DB + filesystem to vector store
