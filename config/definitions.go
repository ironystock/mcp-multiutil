package config

// ToolDefinition contains metadata for each MCP tool
type ToolDefinition struct {
	Name        string
	Description string
	InputSchema map[string]interface{}
}

// PromptDefinition contains metadata for MCP prompts
type PromptDefinition struct {
	Name        string
	Description string
	Arguments   []PromptArgument
}

// PromptArgument defines an argument for a prompt
type PromptArgument struct {
	Name        string
	Description string
	Required    bool
}

// Tools returns all tool definitions
func Tools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "key-val",
			Description: "Store, retrieve, update, or delete key-value pairs. Operations: get, set, delete, list.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"operation": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"get", "set", "delete", "list"},
						"description": "The operation to perform",
					},
					"key": map[string]interface{}{
						"type":        "string",
						"description": "The key to operate on (not required for 'list' operation)",
					},
					"value": map[string]interface{}{
						"type":        "string",
						"description": "The value to set (required only for 'set' operation)",
					},
				},
				"required": []string{"operation"},
			},
		},
		{
			Name:        "vector-store",
			Description: "Store and query vector embeddings. Operations: store, query, delete. Supports semantic similarity search.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"operation": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"store", "query", "delete"},
						"description": "The operation to perform",
					},
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Unique identifier for the vector",
					},
					"vector": map[string]interface{}{
						"type":        "array",
						"items":       map[string]interface{}{"type": "number"},
						"description": "The embedding vector (array of floats)",
					},
					"metadata": map[string]interface{}{
						"type":        "string",
						"description": "JSON metadata associated with the vector",
					},
					"query_vector": map[string]interface{}{
						"type":        "array",
						"items":       map[string]interface{}{"type": "number"},
						"description": "Vector to search for (for query operation)",
					},
					"top_k": map[string]interface{}{
						"type":        "integer",
						"description": "Number of results to return (for query operation)",
						"default":     5,
					},
				},
				"required": []string{"operation"},
			},
		},
		{
			Name:        "rag",
			Description: "Retrieval-augmented generation. Search documents by semantic similarity and retrieve relevant context.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "The search query",
					},
					"top_k": map[string]interface{}{
						"type":        "integer",
						"description": "Number of documents to retrieve",
						"default":     5,
					},
					"doc_type": map[string]interface{}{
						"type":        "string",
						"description": "Filter by document type (md, context, rag)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "embedding",
			Description: "Generate and store text embeddings. Uses a simple hash-based embedding for demonstration (replace with real embedding service).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to generate embeddings for",
					},
					"store": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to store the embedding in the database",
						"default":     false,
					},
					"id": map[string]interface{}{
						"type":        "string",
						"description": "ID to use when storing (auto-generated if not provided)",
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "txt-to-json",
			Description: "Convert unstructured text to structured JSON with automatic schema inference.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to convert to JSON",
					},
					"store": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to store the conversion in the database",
						"default":     false,
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "txt-to-toon",
			Description: "Convert text to ASCII art or cartoon-style representation.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to convert",
					},
					"style": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"banner", "block", "bubble"},
						"description": "ASCII art style",
						"default":     "banner",
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "store-md",
			Description: "Store markdown documents with metadata for later retrieval and search.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"operation": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"store", "get", "list", "delete"},
						"description": "The operation to perform",
					},
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Document ID",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "Markdown content (for store operation)",
					},
					"metadata": map[string]interface{}{
						"type":        "string",
						"description": "JSON metadata (tags, title, etc.)",
					},
				},
				"required": []string{"operation"},
			},
		},
		{
			Name:        "token-count",
			Description: "Count tokens in text using a simple whitespace-based tokenizer.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to count tokens in",
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "tokenize",
			Description: "Split text into individual tokens and optionally store the result.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to tokenize",
					},
					"store": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to store the tokenization result",
						"default":     false,
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "store-context",
			Description: "Store conversation context for retrieval. Useful for maintaining chat history and context.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"operation": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"store", "get", "list", "delete"},
						"description": "The operation to perform",
					},
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Context ID",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "Context content (for store operation)",
					},
					"metadata": map[string]interface{}{
						"type":        "string",
						"description": "JSON metadata (session_id, timestamp, etc.)",
					},
				},
				"required": []string{"operation"},
			},
		},
	}
}

// Prompts returns suggested prompts for users
func Prompts() []PromptDefinition {
	return []PromptDefinition{
		{
			Name:        "store-note",
			Description: "Store a quick note with context",
			Arguments: []PromptArgument{
				{Name: "note", Description: "The note content", Required: true},
				{Name: "tags", Description: "Tags for categorization", Required: false},
			},
		},
		{
			Name:        "semantic-search",
			Description: "Search documents using semantic similarity",
			Arguments: []PromptArgument{
				{Name: "query", Description: "What to search for", Required: true},
			},
		},
	}
}
