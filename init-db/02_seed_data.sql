-- ============================================================
-- 02_seed_data.sql  –  Sample Courses, Learning Paths & KB
-- ============================================================

-- ─── Courses ──────────────────────────────────────────────────────────────────

INSERT INTO courses (title, description, category, difficulty, duration_hours, instructor, tags, prerequisites) VALUES
-- Python Fundamentals
('Introduction to Python',
 'Learn Python from scratch. Variables, control flow, functions, and basic OOP. The essential foundation for all AI and data science work.',
 'Programming', 'beginner', 8.0, 'Alice Nguyen',
 ARRAY['python','programming','beginner'], ARRAY[]::integer[]),

('Python for Data Science',
 'NumPy, Pandas, and Matplotlib for data manipulation and visualisation. Real-world datasets and exploratory analysis techniques.',
 'Data Science', 'intermediate', 12.0, 'Bob Martinez',
 ARRAY['python','data-science','pandas','numpy'], ARRAY[1]),

-- Machine Learning
('Machine Learning Fundamentals',
 'Supervised, unsupervised, and reinforcement learning. Scikit-Learn models: linear regression, decision trees, SVMs, clustering.',
 'Machine Learning', 'intermediate', 16.0, 'Carol Singh',
 ARRAY['machine-learning','scikit-learn','algorithms'], ARRAY[2]),

('Deep Learning with PyTorch',
 'Neural networks, CNNs, RNNs, and transformers. Train, evaluate, and deploy deep learning models with PyTorch.',
 'Deep Learning', 'advanced', 20.0, 'David Chen',
 ARRAY['deep-learning','pytorch','neural-networks','transformers'], ARRAY[3]),

-- LLMs & GenAI
('Introduction to Large Language Models',
 'Architecture of GPT, BERT, and T5. Tokenization, attention mechanisms, and the transformer architecture explained.',
 'GenAI', 'intermediate', 10.0, 'Eva Kowalski',
 ARRAY['llm','transformers','genai','gpt'], ARRAY[4]),

('Prompt Engineering Fundamentals',
 'Zero-shot, few-shot, chain-of-thought, and structured prompting. Techniques for reliable LLM outputs.',
 'GenAI', 'beginner', 6.0, 'Frank Liu',
 ARRAY['prompt-engineering','llm','genai'], ARRAY[5]),

('Advanced Prompt Engineering',
 'Tree-of-thought, self-consistency, RAG prompting patterns, and prompt injection defences.',
 'GenAI', 'advanced', 8.0, 'Frank Liu',
 ARRAY['prompt-engineering','llm','advanced','rag'], ARRAY[6]),

-- AI Agents
('Building AI Agents',
 'Design and implement autonomous AI agents using the ReAct pattern. Tool use, memory, planning, and multi-step reasoning.',
 'AI Agents', 'intermediate', 14.0, 'Grace Park',
 ARRAY['agents','react-pattern','tool-use','langchain'], ARRAY[5]),

('Multi-Agent Systems',
 'Orchestration of multiple specialised agents. CrewAI, AutoGen, and LangGraph for complex agentic workflows.',
 'AI Agents', 'advanced', 16.0, 'Grace Park',
 ARRAY['multi-agent','crewai','autogen','langgraph'], ARRAY[8]),

-- MCP
('Model Context Protocol Basics',
 'Introduction to MCP architecture, JSON-RPC transport, Tools, Resources, and Prompts primitives. Build your first MCP server.',
 'MCP', 'beginner', 8.0, 'Henry Zhang',
 ARRAY['mcp','protocol','tools','resources'], ARRAY[1]),

('MCP Server Development with Go',
 'Build production MCP servers in Go. FastMCP, tool registration, resource serving, SSE transport, and error handling.',
 'MCP', 'intermediate', 12.0, 'Henry Zhang',
 ARRAY['mcp','golang','server','sdk'], ARRAY[10, 14]),

('Advanced MCP Patterns',
 'Multi-server orchestration, gateway patterns, OAuth 2.0 authentication, observability, and production deployment.',
 'MCP', 'advanced', 14.0, 'Henry Zhang',
 ARRAY['mcp','advanced','oauth','multi-server','production'], ARRAY[11]),

-- RAG
('Vector Databases & Embeddings',
 'Understand vector representations, embedding models, and pgvector/Pinecone/Weaviate for semantic search.',
 'RAG', 'intermediate', 10.0, 'Iris Patel',
 ARRAY['vectors','embeddings','pgvector','semantic-search'], ARRAY[5]),

('RAG Systems Design',
 'Build Retrieval-Augmented Generation pipelines. Chunking strategies, HNSW indexing, hybrid search, and evaluation.',
 'RAG', 'advanced', 16.0, 'Iris Patel',
 ARRAY['rag','retrieval','generation','hybrid-search'], ARRAY[13]),

-- Go & Backend
('Go Programming Fundamentals',
 'Goroutines, channels, interfaces, error handling, and idiomatic Go patterns. Build production-ready Go applications.',
 'Programming', 'intermediate', 14.0, 'Jake Thompson',
 ARRAY['golang','programming','concurrency','backend'], ARRAY[]::integer[]),

('Building REST APIs with Go',
 'Gin framework, middleware, JWT auth, PostgreSQL with pgx, Docker packaging, and API testing.',
 'Backend', 'intermediate', 10.0, 'Jake Thompson',
 ARRAY['golang','rest-api','gin','jwt','postgresql'], ARRAY[15]),

-- DevOps & Cloud
('Docker for Developers',
 'Containers, images, volumes, networking, and Docker Compose for multi-service development environments.',
 'DevOps', 'beginner', 8.0, 'Laura Kim',
 ARRAY['docker','containers','devops','compose'], ARRAY[]::integer[]),

('Kubernetes Essentials',
 'Pods, deployments, services, configmaps, and basic HPA. Deploy and manage containerised applications.',
 'DevOps', 'intermediate', 12.0, 'Laura Kim',
 ARRAY['kubernetes','k8s','devops','orchestration'], ARRAY[17]),

-- Security & Production
('Security in AI Systems',
 'Prompt injection attacks, data leakage, RBAC for AI, model governance, and OWASP AI Top 10.',
 'Security', 'advanced', 10.0, 'Mike Johnson',
 ARRAY['security','ai-safety','rbac','prompt-injection'], ARRAY[8]),

('Production ML Systems',
 'MLOps, model monitoring, drift detection, A/B testing, blue-green deployments, and CI/CD for ML.',
 'MLOps', 'advanced', 16.0, 'Mike Johnson',
 ARRAY['mlops','production','monitoring','cicd'], ARRAY[3, 17])
ON CONFLICT DO NOTHING;

-- ─── Learning Paths ──────────────────────────────────────────────────────────

INSERT INTO learning_paths (title, description, course_ids, total_hours, difficulty) VALUES
('AI/ML Engineer Path',
 'From Python basics to production machine learning systems. The complete journey for aspiring AI/ML engineers.',
 ARRAY[1,2,3,4,5,8,20], 96.0, 'advanced'),

('MCP Developer Path',
 'Build enterprise MCP servers and clients with Go. From protocol basics to multi-server orchestration.',
 ARRAY[15,16,10,11,12], 58.0, 'intermediate'),

('GenAI Application Builder',
 'Design and ship GenAI applications: prompt engineering, RAG pipelines, agents, and MCP integrations.',
 ARRAY[1,5,6,7,13,14,8,10], 90.0, 'intermediate'),

('DevOps for AI',
 'Container infrastructure and Kubernetes for deploying AI workloads at scale.',
 ARRAY[17,18,20], 36.0, 'intermediate'),

('AI Security Specialist',
 'Understand and defend against AI-specific threats. From agent security to production governance.',
 ARRAY[8,19,12], 38.0, 'advanced')
ON CONFLICT DO NOTHING;

-- ─── Knowledge Base ───────────────────────────────────────────────────────────

INSERT INTO knowledge_base (title, content, category, source) VALUES
('What is Model Context Protocol (MCP)?',
 'The Model Context Protocol (MCP) is an open standard developed by Anthropic that defines how AI models communicate with external tools, data sources, and services. MCP uses a client-server architecture where an AI host (like Claude Desktop or a custom agent) acts as the MCP client and connects to MCP servers that expose capabilities as Tools, Resources, or Prompts. Communication uses JSON-RPC 2.0 over stdio or SSE/Streamable HTTP transport. MCP solves the M×N integration problem: instead of building N integrations for each of M AI models, you build one MCP server per tool and one MCP client per AI host.',
 'MCP', 'internal'),

('MCP Tools vs Resources vs Prompts',
 'MCP defines three primitive capability types. Tools are callable functions that take typed parameters and return results — analogous to REST POST endpoints or function calls. They are declared with a JSON Schema that the LLM uses for function calling. Resources are URI-addressable read-only data that can be listed and read by the client — analogous to GET endpoints or file reads. Prompts are pre-defined, reusable prompt templates with optional arguments — useful for embedding system prompts or few-shot examples. Most enterprise MCP servers expose primarily Tools and Prompts, with Resources used for large reference documents.',
 'MCP', 'internal'),

('Choosing the Right Search Strategy',
 'When implementing search in an AI application, choose based on query type. Use keyword search (pg_trgm, full-text) when users submit exact product names or codes. Use semantic/vector search (pgvector cosine similarity) when queries are natural language descriptions ("a course about building chatbots"). Use hybrid search when you need high recall and precision — combine BM25 scores with vector similarity using Reciprocal Rank Fusion. Use Graph RAG when the answer requires traversing relationships ("What should I learn before Advanced MCP?") — combine vector seeds with graph traversal to enrich context.',
 'Search', 'internal'),

('pgvector HNSW vs IVFFlat Indexes',
 'pgvector supports two ANN index types. IVFFlat (Inverted File with Flat) partitions vectors into lists and probes a subset at query time. It requires training (VACUUM ANALYZE after bulk insert) and works well for large static datasets. HNSW (Hierarchical Navigable Small World) builds a multi-layer proximity graph; queries traverse from coarse top layers to precise bottom layers. HNSW has better recall, faster queries, and no training step, but uses more memory and slower build time. For production use cases with <= 10M vectors, prefer HNSW with m=16 ef_construction=64 and query ef=50.',
 'Databases', 'internal'),

('Azure OpenAI Embeddings Best Practices',
 'When using Azure OpenAI text-embedding-3-large (3072 dimensions) at scale: batch inputs up to 100 items per API call to reduce latency and cost. Implement exponential backoff on 429 (rate limit) errors. Cache embeddings for repeated content using a hash of the normalised text as the cache key. For long documents, chunk at sentence or paragraph boundaries rather than fixed character counts to preserve semantic coherence. Normalise embeddings before storing (divide by L2 norm) so cosine similarity equals dot product, enabling faster pgvector queries with vector_ip_ops.',
 'Azure', 'internal'),

('ReAct Agent Pattern Explained',
 'ReAct (Reasoning + Acting) is a prompting strategy where the LLM interleaves Thought, Action, and Observation steps in a loop until it produces a final Answer. The LLM first reasons about what it knows and what tools it needs (Thought), then calls a tool (Action), receives the result (Observation), and loops until confident. Implemented with function calling: define all tools as OpenAI-format functions, send to GPT-4o with the user message, detect tool_calls in the response, execute each tool, append results as tool role messages, and repeat until finish_reason is "stop". Limit max iterations (e.g. 10) to prevent infinite loops.',
 'Agents', 'internal'),

('OAuth 2.0 Token Flow for MCP',
 'MCP 2025 spec supports OAuth 2.0 authorization: the MCP client redirects the user to the Authorization Server to obtain an authorization code, exchanges it for an access token, and attaches the token as a Bearer header on all subsequent MCP requests. The MCP server validates the token (JWT signature + expiry + scope) before processing any tool calls. For machine-to-machine flows within a cluster (e.g., agent → MCP server), use the Client Credentials grant: the agent authenticates with client_id and client_secret to obtain a service token without user interaction.',
 'Security', 'internal'),

('Graph RAG: Combining Knowledge Graphs with Vector Search',
 'Graph RAG enriches retrieval by traversing structured relationships in addition to semantic similarity. Step 1: embed the query and retrieve top-k semantically similar nodes (courses, documents). Step 2: use those nodes as seeds for a breadth-first or depth-limited graph traversal to find connected nodes (prerequisites, related topics, co-occurring concepts). Step 3: concatenate all retrieved text into a rich context window. Step 4: pass context + query to an LLM to synthesise the final answer. In PostgreSQL, implement graph traversal with a recursive CTE. This approach is particularly powerful for learning path recommendation where prerequisite chains matter.',
 'RAG', 'internal'),

('Ingestion Pipeline Design Patterns',
 'A robust document ingestion pipeline follows the Extract-Transform-Load (ETL) pattern adapted for AI. Extract: pull from databases, file systems, APIs, and message queues. Transform: parse raw content, normalise encoding, split into semantically coherent chunks (512-1024 tokens), enrich with metadata. Load: generate embeddings via batch API calls, upsert into vector database with idempotent keys to support re-ingestion. Use a pipeline architecture with channels (Go) or async tasks (Python Celery) for parallel processing. Track ingestion runs in a status table to support incremental updates and failure recovery.',
 'Architecture', 'internal'),

('Chunking Strategies for RAG',
 'Chunking strategy significantly impacts RAG quality. Fixed-size chunking (e.g., 512 tokens with 50-token overlap) is simple but splits sentences mid-thought. Sentence-aware chunking preserves sentence boundaries and is better for dense prose. Paragraph chunking is ideal for structured documents with clear sections. Semantic chunking uses an embedding model to detect topic shifts and chunks at semantic boundaries — highest quality but slower. Hierarchical chunking stores both paragraph and document-level embeddings for multi-granularity retrieval. Rule of thumb: chunk size should be 20-30% of the context you plan to provide to the LLM per query.',
 'RAG', 'internal')
ON CONFLICT DO NOTHING;

-- ─── Graph: Build course_nodes ────────────────────────────────────────────────

INSERT INTO course_nodes (course_id, node_type, properties)
SELECT id, 'course', jsonb_build_object('title', title, 'difficulty', difficulty, 'category', category)
FROM courses
ON CONFLICT DO NOTHING;

-- ─── Graph: Build course_edges (prerequisite relationships) ──────────────────

-- Insert prerequisite edges based on the prerequisites column
INSERT INTO course_edges (from_node, to_node, relationship, weight)
SELECT
    src.id  AS from_node,
    dst.id  AS to_node,
    'prerequisite',
    1.0
FROM courses c
JOIN course_nodes src ON src.course_id = c.id
CROSS JOIN LATERAL unnest(c.prerequisites) AS prereq_id
JOIN course_nodes dst ON dst.course_id = prereq_id
ON CONFLICT DO NOTHING;

-- Insert "related" edges between courses sharing 2+ tags
INSERT INTO course_edges (from_node, to_node, relationship, weight)
SELECT DISTINCT
    cn1.id  AS from_node,
    cn2.id  AS to_node,
    'related',
    0.8
FROM courses c1
JOIN courses c2 ON c1.id <> c2.id
    AND array_length(ARRAY(SELECT unnest(c1.tags) INTERSECT SELECT unnest(c2.tags)), 1) >= 2
JOIN course_nodes cn1 ON cn1.course_id = c1.id
JOIN course_nodes cn2 ON cn2.course_id = c2.id
ON CONFLICT DO NOTHING;
