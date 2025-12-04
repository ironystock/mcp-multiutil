package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ironystock/mcp-multiutil/config"
	"github.com/ironystock/mcp-multiutil/storage"
	"github.com/ironystock/mcp-multiutil/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName    = "mcp-multiutil"
	serverVersion = "0.1.0"
	dbPath        = "multiutil.db"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Initialize database
	db, err := storage.New(dbPath)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Create tool handler
	handler := tools.New(db)

	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    serverName,
		Version: serverVersion,
	}, &mcp.ServerOptions{
		HasTools: true,
	})

	// Register all tools
	if err := registerTools(server, handler); err != nil {
		return fmt.Errorf("failed to register tools: %w", err)
	}

	// Create stdio transport
	transport := &mcp.StdioTransport{}

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := server.Run(ctx, transport); err != nil {
			errChan <- err
		}
	}()

	// Wait for shutdown signal or error
	select {
	case <-sigChan:
		log.Println("Received shutdown signal, closing...")
		cancel()
		return nil
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	}
}

func registerTools(server *mcp.Server, handler *tools.Handler) error {
	toolDefs := config.Tools()

	for _, toolDef := range toolDefs {
		tool := &mcp.Tool{
			Name:        toolDef.Name,
			Description: toolDef.Description,
			InputSchema: toolDef.InputSchema,
		}

		switch toolDef.Name {
		case "key-val":
			server.AddTool(tool, makeKeyValHandler(handler))
		case "vector-store":
			server.AddTool(tool, makeVectorStoreHandler(handler))
		case "rag":
			server.AddTool(tool, makeRAGHandler(handler))
		case "embedding":
			server.AddTool(tool, makeEmbeddingHandler(handler))
		case "txt-to-json":
			server.AddTool(tool, makeTxtToJSONHandler(handler))
		case "txt-to-toon":
			server.AddTool(tool, makeTxtToToonHandler(handler))
		case "store-md":
			server.AddTool(tool, makeStoreMdHandler(handler))
		case "token-count":
			server.AddTool(tool, makeTokenCountHandler(handler))
		case "tokenize":
			server.AddTool(tool, makeTokenizeHandler(handler))
		case "store-context":
			server.AddTool(tool, makeStoreContextHandler(handler))
		}
	}

	return nil
}

// Tool handler wrappers

func makeKeyValHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		operation := getStringArg(args, "operation", "")
		key := getStringArg(args, "key", "")
		value := getStringArg(args, "value", "")

		result, err := h.KeyVal(ctx, operation, key, value)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeVectorStoreHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		operation := getStringArg(args, "operation", "")
		id := getStringArg(args, "id", "")
		metadata := getStringArg(args, "metadata", "")
		vector := getFloatArrayArg(args, "vector")
		queryVector := getFloatArrayArg(args, "query_vector")
		topK := getIntArg(args, "top_k", 5)

		result, err := h.VectorStore(ctx, operation, id, vector, metadata, queryVector, topK)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeRAGHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		query := getStringArg(args, "query", "")
		docType := getStringArg(args, "doc_type", "")
		topK := getIntArg(args, "top_k", 5)

		result, err := h.RAG(ctx, query, docType, topK)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeEmbeddingHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		text := getStringArg(args, "text", "")
		store := getBoolArg(args, "store", false)
		id := getStringArg(args, "id", "")

		result, err := h.Embedding(ctx, text, store, id)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeTxtToJSONHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		text := getStringArg(args, "text", "")
		store := getBoolArg(args, "store", false)

		result, err := h.TxtToJSON(ctx, text, store)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeTxtToToonHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		text := getStringArg(args, "text", "")
		style := getStringArg(args, "style", "banner")

		result, err := h.TxtToToon(ctx, text, style)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeStoreMdHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		operation := getStringArg(args, "operation", "")
		id := getStringArg(args, "id", "")
		content := getStringArg(args, "content", "")
		metadata := getStringArg(args, "metadata", "")

		result, err := h.StoreMd(ctx, operation, id, content, metadata)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeTokenCountHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		text := getStringArg(args, "text", "")

		result, err := h.TokenCount(ctx, text)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeTokenizeHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		text := getStringArg(args, "text", "")
		store := getBoolArg(args, "store", false)

		result, err := h.Tokenize(ctx, text, store)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

func makeStoreContextHandler(h *tools.Handler) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
			return nil, fmt.Errorf("failed to unmarshal arguments: %w", err)
		}

		operation := getStringArg(args, "operation", "")
		id := getStringArg(args, "id", "")
		content := getStringArg(args, "content", "")
		metadata := getStringArg(args, "metadata", "")

		result, err := h.StoreContext(ctx, operation, id, content, metadata)
		if err != nil {
			return nil, err
		}

		return makeResult(result), nil
	}
}

// Helper functions

func getStringArg(args map[string]interface{}, key, defaultVal string) string {
	if val, ok := args[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultVal
}

func getIntArg(args map[string]interface{}, key string, defaultVal int) int {
	if val, ok := args[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		}
	}
	return defaultVal
}

func getBoolArg(args map[string]interface{}, key string, defaultVal bool) bool {
	if val, ok := args[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return defaultVal
}

func getFloatArrayArg(args map[string]interface{}, key string) []float64 {
	if val, ok := args[key]; ok {
		if arr, ok := val.([]interface{}); ok {
			result := make([]float64, 0, len(arr))
			for _, v := range arr {
				if f, ok := v.(float64); ok {
					result = append(result, f)
				}
			}
			return result
		}
	}
	return nil
}

func makeResult(data interface{}) *mcp.CallToolResult {
	jsonData, _ := json.Marshal(data)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(jsonData),
			},
		},
	}
}
