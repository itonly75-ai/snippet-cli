package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(homeDir, ".snippet-cli.db")

	// <-- ALTERADO AQUI (de "sqlite3" para "sqlite")
	DB, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS snippets (
		id TEXT PRIMARY KEY,
		title TEXT,
		content TEXT NOT NULL,
		language TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS tags (
		id TEXT PRIMARY KEY,
		name TEXT UNIQUE NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS snippet_tags (
		snippet_id TEXT,
		tag_id TEXT,
		PRIMARY KEY (snippet_id, tag_id),
		FOREIGN KEY (snippet_id) REFERENCES snippets(id),
		FOREIGN KEY (tag_id) REFERENCES tags(id)
	);

		CREATE TABLE IF NOT EXISTS sync_state (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		last_sync_at DATETIME DEFAULT '1970-01-01T00:00:00Z',
		token TEXT
	);
	-- Garante que existe sempre uma linha para atualizarmos
	INSERT OR IGNORE INTO sync_state (id, last_sync_at, token) VALUES (1, '1970-01-01T00:00:00Z', '');
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Erro ao criar tabelas: %v", err)
	}
}
