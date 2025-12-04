package storage

import (
	"database/sql"
	"fmt"
	"os"
	"sync"

	_ "github.com/tursodatabase/go-libsql"
)

// DB wraps the libSQL database with in-memory operation and disk persistence
type DB struct {
	conn     *sql.DB
	filePath string
	mu       sync.RWMutex
}

// New creates a new database instance
// If dbPath exists, it loads from disk into memory
// If dbPath doesn't exist, it creates a new in-memory database
func New(dbPath string) (*DB, error) {
	db := &DB{
		filePath: dbPath,
	}

	// Check if file exists
	fileExists := false
	if _, err := os.Stat(dbPath); err == nil {
		fileExists = true
	}

	// Open database (libsql will use file:memory mode)
	connStr := fmt.Sprintf("file:%s", dbPath)
	conn, err := sql.Open("libsql", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.conn = conn

	// Initialize schema if this is a new database
	if !fileExists {
		if err := db.initSchema(); err != nil {
			conn.Close()
			return nil, fmt.Errorf("failed to initialize schema: %w", err)
		}
	}

	return db, nil
}

// initSchema creates all necessary tables
func (db *DB) initSchema() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	schema := `
		-- Key-value store
		CREATE TABLE IF NOT EXISTS key_value (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		-- Vector store
		CREATE TABLE IF NOT EXISTS vectors (
			id TEXT PRIMARY KEY,
			vector BLOB NOT NULL,
			metadata TEXT,
			dimension INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		-- Documents for RAG, markdown storage, and context
		CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			content TEXT NOT NULL,
			doc_type TEXT NOT NULL, -- 'md', 'context', 'rag'
			metadata TEXT,
			vector_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (vector_id) REFERENCES vectors(id)
		);

		-- JSON data storage
		CREATE TABLE IF NOT EXISTS json_data (
			id TEXT PRIMARY KEY,
			original_text TEXT NOT NULL,
			json_content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		-- Token data (for tokenization analysis)
		CREATE TABLE IF NOT EXISTS tokens (
			id TEXT PRIMARY KEY,
			text TEXT NOT NULL,
			token_count INTEGER NOT NULL,
			tokens TEXT, -- JSON array of tokens
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		-- Create indexes for common queries
		CREATE INDEX IF NOT EXISTS idx_documents_type ON documents(doc_type);
		CREATE INDEX IF NOT EXISTS idx_documents_vector ON documents(vector_id);
		CREATE INDEX IF NOT EXISTS idx_vectors_dimension ON vectors(dimension);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// Close persists the database to disk and closes the connection
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.conn != nil {
		// libsql automatically persists to disk when using file: URL
		return db.conn.Close()
	}
	return nil
}

// Conn returns the underlying database connection for queries
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// Begin starts a new transaction
func (db *DB) Begin() (*sql.Tx, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.conn.Begin()
}
