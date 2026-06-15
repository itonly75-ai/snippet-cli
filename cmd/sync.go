package cmd

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"snippet-cli/db"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

type Tag struct {
	Name string `json:"name"`
}

type Snippet struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Content   string  `json:"content"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	DeletedAt *string `json:"deleted_at"`
	Tags      []Tag   `json:"tags"` // <-- AGORA TEMOS TAGS!
}

type SyncPayload struct {
	LastSyncAt string    `json:"last_sync_at"`
	Snippets   []Snippet `json:"snippets"`
}

type SyncResponse struct {
	ServerTimestamp string    `json:"server_timestamp"`
	PullChanges     []Snippet `json:"pull_changes"`
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sincroniza os snippets locais com a nuvem",
	Run: func(cmd *cobra.Command, args []string) {
		var token, lastSyncAt string
		db.DB.QueryRow(`SELECT token, last_sync_at FROM sync_state WHERE id = 1`).Scan(&token, &lastSyncAt)

		// 1. PUSH: Ler snippets e as suas tags
		rows, _ := db.DB.Query(`SELECT id, title, content, created_at, updated_at, deleted_at FROM snippets`)
		var snippetsToPush []Snippet
		for rows.Next() {
			var s Snippet
			var deletedAt sql.NullString
			rows.Scan(&s.ID, &s.Title, &s.Content, &s.CreatedAt, &s.UpdatedAt, &deletedAt)
			if deletedAt.Valid {
				s.DeletedAt = &deletedAt.String
			}

			// Buscar as tags deste snippet
			tagRows, _ := db.DB.Query(`SELECT t.name FROM tags t JOIN snippet_tags st ON t.id = st.tag_id WHERE st.snippet_id = ?`, s.ID)
			for tagRows.Next() {
				var tagName string
				tagRows.Scan(&tagName)
				s.Tags = append(s.Tags, Tag{Name: tagName})
			}
			tagRows.Close()
			snippetsToPush = append(snippetsToPush, s)
		}
		rows.Close()

		// 2. Enviar para a API
		payload := SyncPayload{LastSyncAt: lastSyncAt, Snippets: snippetsToPush}
		jsonData, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "http://localhost:8081/api/sync", bytes.NewBuffer(jsonData))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			log.Fatalf("❌ Erro na sincronização")
		}
		defer resp.Body.Close()

		// 3. PULL: Guardar novidades e as suas tags
		var result SyncResponse
		body, _ := io.ReadAll(resp.Body)
		json.Unmarshal(body, &result)

		now := time.Now().UTC().Format(time.RFC3339)
		for _, s := range result.PullChanges {
			db.DB.Exec(`INSERT INTO snippets (id, title, content, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET title=excluded.title, content=excluded.content, updated_at=excluded.updated_at, deleted_at=excluded.deleted_at`, s.ID, s.Title, s.Content, s.CreatedAt, s.UpdatedAt, s.DeletedAt)

			// Atualizar tags locais
			db.DB.Exec(`DELETE FROM snippet_tags WHERE snippet_id = ?`, s.ID)
			for _, t := range s.Tags {
				tagID := uuid.New().String()
				db.DB.Exec(`INSERT INTO tags (id, name, created_at, updated_at) VALUES (?, ?, ?, ?) ON CONFLICT(name) DO NOTHING`, tagID, t.Name, now, now)
				var existingTagID string
				db.DB.QueryRow(`SELECT id FROM tags WHERE name = ?`, t.Name).Scan(&existingTagID)
				db.DB.Exec(`INSERT INTO snippet_tags (snippet_id, tag_id) VALUES (?, ?)`, s.ID, existingTagID)
			}
		}

		db.DB.Exec(`UPDATE sync_state SET last_sync_at = ? WHERE id = 1`, result.ServerTimestamp)
		fmt.Printf("🔄 Sync concluído! %d enviados, %d recebidos.\n", len(snippetsToPush), len(result.PullChanges))
	},
}

func init() { rootCmd.AddCommand(syncCmd) }
