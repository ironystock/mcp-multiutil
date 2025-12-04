package tools

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/ironystock/mcp-multiutil/storage"
)

// Handler wraps all tool handlers with shared database access
type Handler struct {
	db *storage.DB
}

// New creates a new tool handler
func New(db *storage.DB) *Handler {
	return &Handler{db: db}
}

// KeyVal handles key-value operations
func (h *Handler) KeyVal(ctx context.Context, operation, key, value string) (map[string]interface{}, error) {
	switch operation {
	case "get":
		if key == "" {
			return nil, fmt.Errorf("key is required for get operation")
		}
		var val string
		err := h.db.Conn().QueryRowContext(ctx, "SELECT value FROM key_value WHERE key = ?", key).Scan(&val)
		if err == sql.ErrNoRows {
			return map[string]interface{}{"found": false}, nil
		}
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"found": true, "key": key, "value": val}, nil

	case "set":
		if key == "" || value == "" {
			return nil, fmt.Errorf("key and value are required for set operation")
		}
		_, err := h.db.Conn().ExecContext(ctx,
			"INSERT INTO key_value (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP) ON CONFLICT(key) DO UPDATE SET value = ?, updated_at = CURRENT_TIMESTAMP",
			key, value, value)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"success": true, "key": key}, nil

	case "delete":
		if key == "" {
			return nil, fmt.Errorf("key is required for delete operation")
		}
		result, err := h.db.Conn().ExecContext(ctx, "DELETE FROM key_value WHERE key = ?", key)
		if err != nil {
			return nil, err
		}
		rows, _ := result.RowsAffected()
		return map[string]interface{}{"success": true, "deleted": rows > 0}, nil

	case "list":
		rows, err := h.db.Conn().QueryContext(ctx, "SELECT key, value FROM key_value ORDER BY key")
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		items := []map[string]string{}
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				return nil, err
			}
			items = append(items, map[string]string{"key": k, "value": v})
		}
		return map[string]interface{}{"items": items, "count": len(items)}, nil

	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// VectorStore handles vector storage and similarity search
func (h *Handler) VectorStore(ctx context.Context, operation, id string, vector []float64, metadata string, queryVector []float64, topK int) (map[string]interface{}, error) {
	switch operation {
	case "store":
		if id == "" {
			id = uuid.New().String()
		}
		if len(vector) == 0 {
			return nil, fmt.Errorf("vector is required for store operation")
		}

		vectorBytes, err := vectorToBytes(vector)
		if err != nil {
			return nil, err
		}

		_, err = h.db.Conn().ExecContext(ctx,
			"INSERT INTO vectors (id, vector, metadata, dimension) VALUES (?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET vector = ?, metadata = ?, dimension = ?",
			id, vectorBytes, metadata, len(vector), vectorBytes, metadata, len(vector))
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"success": true, "id": id, "dimension": len(vector)}, nil

	case "query":
		if len(queryVector) == 0 {
			return nil, fmt.Errorf("query_vector is required for query operation")
		}
		if topK <= 0 {
			topK = 5
		}

		// Simple cosine similarity search
		rows, err := h.db.Conn().QueryContext(ctx, "SELECT id, vector, metadata FROM vectors WHERE dimension = ?", len(queryVector))
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		type result struct {
			ID         string
			Similarity float64
			Metadata   string
		}
		results := []result{}

		for rows.Next() {
			var resID string
			var vectorBytes []byte
			var meta sql.NullString
			if err := rows.Scan(&resID, &vectorBytes, &meta); err != nil {
				return nil, err
			}

			storedVec, err := bytesToVector(vectorBytes)
			if err != nil {
				continue
			}

			similarity := cosineSimilarity(queryVector, storedVec)
			results = append(results, result{
				ID:         resID,
				Similarity: similarity,
				Metadata:   meta.String,
			})
		}

		// Sort by similarity (descending)
		for i := 0; i < len(results); i++ {
			for j := i + 1; j < len(results); j++ {
				if results[j].Similarity > results[i].Similarity {
					results[i], results[j] = results[j], results[i]
				}
			}
		}

		// Limit to topK
		if len(results) > topK {
			results = results[:topK]
		}

		return map[string]interface{}{"results": results, "count": len(results)}, nil

	case "delete":
		if id == "" {
			return nil, fmt.Errorf("id is required for delete operation")
		}
		result, err := h.db.Conn().ExecContext(ctx, "DELETE FROM vectors WHERE id = ?", id)
		if err != nil {
			return nil, err
		}
		rows, _ := result.RowsAffected()
		return map[string]interface{}{"success": true, "deleted": rows > 0}, nil

	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// RAG performs retrieval-augmented generation
func (h *Handler) RAG(ctx context.Context, query, docType string, topK int) (map[string]interface{}, error) {
	if topK <= 0 {
		topK = 5
	}

	// Generate embedding for query
	queryVec := simpleEmbedding(query)

	// Find documents with vectors
	querySQL := `
		SELECT d.id, d.content, d.metadata, v.vector
		FROM documents d
		LEFT JOIN vectors v ON d.vector_id = v.id
		WHERE v.vector IS NOT NULL
	`
	args := []interface{}{}

	if docType != "" {
		querySQL += " AND d.doc_type = ?"
		args = append(args, docType)
	}

	rows, err := h.db.Conn().QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type result struct {
		ID         string
		Content    string
		Metadata   string
		Similarity float64
	}
	results := []result{}

	for rows.Next() {
		var id, content string
		var metadata sql.NullString
		var vectorBytes []byte

		if err := rows.Scan(&id, &content, &metadata, &vectorBytes); err != nil {
			return nil, err
		}

		storedVec, err := bytesToVector(vectorBytes)
		if err != nil {
			continue
		}

		similarity := cosineSimilarity(queryVec, storedVec)
		results = append(results, result{
			ID:         id,
			Content:    content,
			Metadata:   metadata.String,
			Similarity: similarity,
		})
	}

	// Sort by similarity
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Similarity > results[i].Similarity {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if len(results) > topK {
		results = results[:topK]
	}

	return map[string]interface{}{"documents": results, "count": len(results)}, nil
}

// Embedding generates embeddings for text
func (h *Handler) Embedding(ctx context.Context, text string, store bool, id string) (map[string]interface{}, error) {
	vec := simpleEmbedding(text)

	result := map[string]interface{}{
		"embedding": vec,
		"dimension": len(vec),
	}

	if store {
		if id == "" {
			id = uuid.New().String()
		}

		vectorBytes, err := vectorToBytes(vec)
		if err != nil {
			return nil, err
		}

		_, err = h.db.Conn().ExecContext(ctx,
			"INSERT INTO vectors (id, vector, metadata, dimension) VALUES (?, ?, ?, ?)",
			id, vectorBytes, fmt.Sprintf(`{"text": "%s"}`, text), len(vec))
		if err != nil {
			return nil, err
		}
		result["stored"] = true
		result["id"] = id
	}

	return result, nil
}

// TxtToJSON converts text to JSON
func (h *Handler) TxtToJSON(ctx context.Context, text string, store bool) (map[string]interface{}, error) {
	// Simple JSON conversion - extract key-value pairs from text
	lines := strings.Split(text, "\n")
	jsonData := make(map[string]interface{})

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Try to parse as key: value
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			jsonData[key] = value
		} else {
			// Add as numbered entry
			idx := len(jsonData)
			jsonData[fmt.Sprintf("item_%d", idx)] = line
		}
	}

	jsonStr, err := json.Marshal(jsonData)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"json": jsonData,
	}

	if store {
		id := uuid.New().String()
		_, err = h.db.Conn().ExecContext(ctx,
			"INSERT INTO json_data (id, original_text, json_content) VALUES (?, ?, ?)",
			id, text, string(jsonStr))
		if err != nil {
			return nil, err
		}
		result["stored"] = true
		result["id"] = id
	}

	return result, nil
}

// TxtToToon converts text to ASCII art
func (h *Handler) TxtToToon(ctx context.Context, text, style string) (map[string]interface{}, error) {
	var art string

	switch style {
	case "banner":
		art = bannerStyle(text)
	case "block":
		art = blockStyle(text)
	case "bubble":
		art = bubbleStyle(text)
	default:
		art = bannerStyle(text)
	}

	return map[string]interface{}{"ascii_art": art, "style": style}, nil
}

// StoreMd handles markdown document storage
func (h *Handler) StoreMd(ctx context.Context, operation, id, content, metadata string) (map[string]interface{}, error) {
	switch operation {
	case "store":
		if id == "" {
			id = uuid.New().String()
		}
		if content == "" {
			return nil, fmt.Errorf("content is required for store operation")
		}

		_, err := h.db.Conn().ExecContext(ctx,
			"INSERT INTO documents (id, content, doc_type, metadata) VALUES (?, ?, 'md', ?) ON CONFLICT(id) DO UPDATE SET content = ?, metadata = ?",
			id, content, metadata, content, metadata)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"success": true, "id": id}, nil

	case "get":
		if id == "" {
			return nil, fmt.Errorf("id is required for get operation")
		}
		var cont, meta string
		err := h.db.Conn().QueryRowContext(ctx,
			"SELECT content, COALESCE(metadata, '') FROM documents WHERE id = ? AND doc_type = 'md'", id).Scan(&cont, &meta)
		if err == sql.ErrNoRows {
			return map[string]interface{}{"found": false}, nil
		}
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"found": true, "id": id, "content": cont, "metadata": meta}, nil

	case "list":
		rows, err := h.db.Conn().QueryContext(ctx,
			"SELECT id, COALESCE(metadata, '') FROM documents WHERE doc_type = 'md' ORDER BY created_at DESC")
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		items := []map[string]string{}
		for rows.Next() {
			var docID, meta string
			if err := rows.Scan(&docID, &meta); err != nil {
				return nil, err
			}
			items = append(items, map[string]string{"id": docID, "metadata": meta})
		}
		return map[string]interface{}{"documents": items, "count": len(items)}, nil

	case "delete":
		if id == "" {
			return nil, fmt.Errorf("id is required for delete operation")
		}
		result, err := h.db.Conn().ExecContext(ctx, "DELETE FROM documents WHERE id = ? AND doc_type = 'md'", id)
		if err != nil {
			return nil, err
		}
		rows, _ := result.RowsAffected()
		return map[string]interface{}{"success": true, "deleted": rows > 0}, nil

	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// TokenCount counts tokens in text
func (h *Handler) TokenCount(ctx context.Context, text string) (map[string]interface{}, error) {
	tokens := tokenize(text)
	return map[string]interface{}{
		"token_count": len(tokens),
		"text_length": len(text),
	}, nil
}

// Tokenize splits text into tokens
func (h *Handler) Tokenize(ctx context.Context, text string, store bool) (map[string]interface{}, error) {
	tokens := tokenize(text)

	result := map[string]interface{}{
		"tokens":      tokens,
		"token_count": len(tokens),
	}

	if store {
		id := uuid.New().String()
		tokensJSON, _ := json.Marshal(tokens)
		_, err := h.db.Conn().ExecContext(ctx,
			"INSERT INTO tokens (id, text, token_count, tokens) VALUES (?, ?, ?, ?)",
			id, text, len(tokens), string(tokensJSON))
		if err != nil {
			return nil, err
		}
		result["stored"] = true
		result["id"] = id
	}

	return result, nil
}

// StoreContext handles conversation context storage
func (h *Handler) StoreContext(ctx context.Context, operation, id, content, metadata string) (map[string]interface{}, error) {
	switch operation {
	case "store":
		if id == "" {
			id = uuid.New().String()
		}
		if content == "" {
			return nil, fmt.Errorf("content is required for store operation")
		}

		_, err := h.db.Conn().ExecContext(ctx,
			"INSERT INTO documents (id, content, doc_type, metadata) VALUES (?, ?, 'context', ?) ON CONFLICT(id) DO UPDATE SET content = ?, metadata = ?",
			id, content, metadata, content, metadata)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"success": true, "id": id}, nil

	case "get":
		if id == "" {
			return nil, fmt.Errorf("id is required for get operation")
		}
		var cont, meta string
		err := h.db.Conn().QueryRowContext(ctx,
			"SELECT content, COALESCE(metadata, '') FROM documents WHERE id = ? AND doc_type = 'context'", id).Scan(&cont, &meta)
		if err == sql.ErrNoRows {
			return map[string]interface{}{"found": false}, nil
		}
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"found": true, "id": id, "content": cont, "metadata": meta}, nil

	case "list":
		rows, err := h.db.Conn().QueryContext(ctx,
			"SELECT id, COALESCE(metadata, ''), created_at FROM documents WHERE doc_type = 'context' ORDER BY created_at DESC")
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		items := []map[string]string{}
		for rows.Next() {
			var docID, meta, created string
			if err := rows.Scan(&docID, &meta, &created); err != nil {
				return nil, err
			}
			items = append(items, map[string]string{"id": docID, "metadata": meta, "created_at": created})
		}
		return map[string]interface{}{"contexts": items, "count": len(items)}, nil

	case "delete":
		if id == "" {
			return nil, fmt.Errorf("id is required for delete operation")
		}
		result, err := h.db.Conn().ExecContext(ctx, "DELETE FROM documents WHERE id = ? AND doc_type = 'context'", id)
		if err != nil {
			return nil, err
		}
		rows, _ := result.RowsAffected()
		return map[string]interface{}{"success": true, "deleted": rows > 0}, nil

	default:
		return nil, fmt.Errorf("unknown operation: %s", operation)
	}
}

// Helper functions

func simpleEmbedding(text string) []float64 {
	// Simple hash-based embedding (128 dimensions)
	// This is a placeholder - replace with real embedding service
	hash := sha256.Sum256([]byte(text))
	vec := make([]float64, 128)
	for i := 0; i < 128; i++ {
		vec[i] = float64(hash[i%32]) / 255.0
	}
	return vec
}

func tokenize(text string) []string {
	// Simple whitespace-based tokenization
	fields := strings.Fields(text)
	tokens := []string{}
	for _, field := range fields {
		// Split on punctuation
		field = strings.Trim(field, ".,!?;:()'\"")
		if field != "" {
			tokens = append(tokens, field)
		}
	}
	return tokens
}

func vectorToBytes(vec []float64) ([]byte, error) {
	buf := make([]byte, len(vec)*8)
	for i, v := range vec {
		binary.LittleEndian.PutUint64(buf[i*8:], math.Float64bits(v))
	}
	return buf, nil
}

func bytesToVector(b []byte) ([]float64, error) {
	if len(b)%8 != 0 {
		return nil, fmt.Errorf("invalid vector bytes length")
	}
	vec := make([]float64, len(b)/8)
	for i := 0; i < len(vec); i++ {
		vec[i] = math.Float64frombits(binary.LittleEndian.Uint64(b[i*8:]))
	}
	return vec, nil
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dotProduct, normA, normB float64
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

func bannerStyle(text string) string {
	text = strings.ToUpper(text)
	border := strings.Repeat("=", len(text)+4)
	return fmt.Sprintf("%s\n| %s |\n%s", border, text, border)
}

func blockStyle(text string) string {
	lines := strings.Split(text, " ")
	result := ""
	for _, line := range lines {
		result += "█ " + line + "\n"
	}
	return result
}

func bubbleStyle(text string) string {
	length := len(text)
	top := " " + strings.Repeat("_", length+2)
	middle := "( " + text + " )"
	bottom := " " + strings.Repeat("-", length+2)
	return fmt.Sprintf("%s\n%s\n%s", top, middle, bottom)
}
