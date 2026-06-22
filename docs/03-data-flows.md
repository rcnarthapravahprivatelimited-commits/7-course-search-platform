# Data Flow Diagrams

Three detailed data flows: Ingestion Pipeline, RAG Search, and Graph RAG.

---

## 1. Ingestion Pipeline

```mermaid
flowchart TD
    subgraph Sources["Stage 1 — Producers (3 goroutines)"]
        S1["produceCourses<br/>SELECT * FROM courses<br/>→ Document{source='course'}"]
        S2["produceKBArticles<br/>SELECT * FROM knowledge_base<br/>→ Document{source='kb'}"]
        S3["produceFiles<br/>WalkDir /data *.md *.txt<br/>→ Document{source='file'}"]
    end

    subgraph CH1["chan Document (buffer 100)"]
        DC[" "]
    end

    subgraph Chunker["Stage 2 — Chunker (1 goroutine)"]
        CK["chunkDocuments<br/>chunkText(content, 2048, 200)<br/>break at \\n\\n or '. '<br/>→ Chunk{Doc, ChunkIndex, Content}"]
    end

    subgraph CH2["chan Chunk (buffer 500)"]
        CC[" "]
    end

    subgraph Embedder["Stage 3 — Embedder (1 goroutine, batched)"]
        EM["embedChunks<br/>batch=10 chunks<br/>→ Azure OpenAI CreateEmbeddings<br/>model: text-embedding-3-large<br/>retry x3 with exponential backoff<br/>→ EmbeddedChunk{Chunk, []float32}"]
    end

    subgraph CH3["chan EmbeddedChunk (buffer 200)"]
        CE[" "]
    end

    subgraph Storage["Stage 4 — Storage (main goroutine)"]
        ST["storeEmbeddings<br/>source='course' → UpsertCourseEmbedding<br/>source='kb'     → UpsertKBEmbedding<br/>source='file'   → UpsertFileEmbedding<br/>ON CONFLICT DO NOTHING"]
    end

    AZ["Azure OpenAI<br/>text-embedding-3-large<br/>1536-dim vectors"]
    PG[("PostgreSQL<br/>course_embeddings<br/>kb_embeddings<br/>file_embeddings<br/>(HNSW index)")]
    LOG["LogIngestionRun()<br/>ingestion_runs table"]

    S1 & S2 & S3 --> DC
    DC --> CK --> CC --> EM --> CE --> ST
    EM <--> AZ
    ST --> PG
    ST --> LOG
```

**Pipeline configuration (from env):**

| Variable | Default | Purpose |
|----------|---------|---------|
| `CHUNK_SIZE` | 2048 | Max characters per chunk |
| `CHUNK_OVERLAP` | 200 | Character overlap between chunks |
| `EMBEDDING_BATCH_SIZE` | 10 | Chunks per Azure API call |

---

## 2. RAG Search Data Flow (`search_rag`)

```mermaid
sequenceDiagram
    actor U as User
    participant AG as Agent (ReAct Loop)
    participant MCP as MCP Server
    participant AZ as Azure OpenAI
    participant PG as PostgreSQL

    U->>AG: "How does tool calling work in MCP?"
    AG->>AZ: ChatCompletion (GPT-4o)<br/>+ tool: search_rag definition
    AZ-->>AG: tool_call: search_rag(query="tool calling MCP")

    AG->>MCP: tools/call search_rag<br/>{ query, source="all", top_k=5 }

    Note over MCP: Step 1 — Embed query
    MCP->>AZ: CreateEmbeddings(["tool calling MCP"])
    AZ-->>MCP: query_vector [1536 float32]

    Note over MCP: Step 2 — Vector search
    MCP->>PG: SELECT content, source, 1-(embedding<=>$v) AS score<br/>FROM course_embeddings<br/>UNION ALL kb_embeddings UNION ALL file_embeddings<br/>ORDER BY score DESC LIMIT 5
    PG-->>MCP: top-5 chunks + scores

    Note over MCP: Step 3 — GPT synthesis
    MCP->>AZ: ChatCompletion(system + context chunks + user query)
    AZ-->>MCP: synthesised answer paragraph

    MCP-->>AG: tool result: { answer, sources[] }
    AG->>AZ: ChatCompletion (with tool result in messages)
    AZ-->>AG: final answer (finish_reason=stop)
    AG-->>U: answer
```

---

## 3. Graph RAG Data Flow (`search_graph_rag`)

```mermaid
sequenceDiagram
    actor U as User
    participant AG as Agent
    participant MCP as MCP Server
    participant AZ as Azure OpenAI
    participant PG as PostgreSQL

    U->>AG: "What should I learn after Python basics?"
    AG->>AZ: ChatCompletion + tool: search_graph_rag
    AZ-->>AG: tool_call: search_graph_rag(query="after Python basics", max_depth=2)

    AG->>MCP: tools/call search_graph_rag<br/>{ query, top_k=3, max_depth=2 }

    Note over MCP: Step 1 — Embed query
    MCP->>AZ: CreateEmbeddings([query])
    AZ-->>MCP: query_vector [1536 float32]

    Note over MCP: Step 2 — Find seed course nodes
    MCP->>PG: cosine search on course_embeddings<br/>→ seed_course_ids (top_k=3)
    PG-->>MCP: [course_id_A, course_id_B, course_id_C]

    Note over MCP: Step 3 — Graph traversal (recursive CTE)
    MCP->>PG: WITH RECURSIVE graph AS (<br/>  SELECT course_nodes WHERE id IN seeds<br/>  UNION ALL<br/>  SELECT n FROM course_nodes n<br/>  JOIN course_edges e ON e.from_node=graph.id<br/>  WHERE depth < max_depth<br/>)<br/>SELECT * FROM graph ORDER BY depth
    PG-->>MCP: expanded node set with relation labels

    Note over MCP: Step 4 — GPT synthesis
    MCP->>AZ: ChatCompletion(nodes_as_context + user_query)
    AZ-->>MCP: structured learning path recommendation

    MCP-->>AG: tool result: { answer, graph_nodes[] }
    AG-->>U: final answer with graph-augmented recommendation
```

**Graph schema:**

```
course_nodes: id, course_id (FK), title, description
course_edges: from_node, to_node, relation ("prerequisite"|"next_step"|"related"), weight
```

HNSW vector indexes (`m=16, ef_construction=64`) are created on all three embedding tables for fast approximate nearest-neighbour search.

---

## 4. Frontend → Backend API Flow

```mermaid
flowchart LR
    subgraph React["React SPA (:3000)"]
        CP[Chat.jsx\nPOST /api/chat]
        CO[Courses.jsx\nGET /api/courses]
        LP[LearningPaths.jsx\nGET /api/paths]
        LG[Login.jsx\nPOST /api/auth/login]
        AX["axios interceptor\n→ attach Bearer JWT\n← 401 → /login"]
    end

    subgraph Nginx["nginx (proxy)"]
        PR["/api/* → backend:8083\n/* → SPA index.html"]
    end

    subgraph BE["Backend (:8083)"]
        R1["POST /api/auth/login\n→ proxy to auth-server"]
        R2["POST /api/chat\n← JWT verify\n→ proxy to agent"]
        R3["GET /api/courses\n← JWT verify\n→ pool.ListCourses"]
        R4["GET /api/paths\n← JWT verify\n→ pool.ListLearningPaths"]
    end

    CP & CO & LP & LG --> AX --> PR
    PR --> R1 & R2 & R3 & R4
```
