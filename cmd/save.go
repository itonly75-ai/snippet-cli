package cmd

import (
	"fmt"
	"log"
	"snippet-cli/db"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var (
	title string
	tags  []string
)

var saveCmd = &cobra.Command{
	Use:   "save [comando]",
	Short: "Guarda um novo snippet",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		content := strings.Join(args, " ")
		id := uuid.New().String()
		now := time.Now().UTC().Format(time.RFC3339)

		// 1. Guardar o Snippet
		_, err := db.DB.Exec(`INSERT INTO snippets (id, title, content, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, id, title, content, now, now)
		if err != nil {
			log.Fatalf("Erro ao guardar snippet: %v", err)
		}

		// 2. Guardar as Tags
		if len(tags) > 0 {
			for _, tagName := range tags {
				tagName = strings.ToLower(tagName)
				tagID := uuid.New().String()
				
				// Insere a tag se não existir
				_, _ = db.DB.Exec(`INSERT INTO tags (id, name, created_at, updated_at) VALUES (?, ?, ?, ?) ON CONFLICT(name) DO NOTHING`, tagID, tagName, now, now)
				
				// Vai buscar o ID da tag (quer tenha sido acabada de criar ou já existisse)
				var existingTagID string
				db.DB.QueryRow(`SELECT id FROM tags WHERE name = ?`, tagName).Scan(&existingTagID)

				// Liga o snippet à tag
				_, _ = db.DB.Exec(`INSERT INTO snippet_tags (snippet_id, tag_id) VALUES (?, ?)`, id, existingTagID)
			}
		}

		fmt.Printf("✅ Snippet guardado com sucesso!\n")
		fmt.Printf("ID: %s\nComando: %s\n", id[:8], content)
		if len(tags) > 0 {
			fmt.Printf("🏷️  Tags: %s\n", strings.Join(tags, ", "))
		}
	},
}

func init() {
	rootCmd.AddCommand(saveCmd)
	saveCmd.Flags().StringVarP(&title, "title", "t", "", "Título do snippet")
	saveCmd.Flags().StringSliceVar(&tags, "tag", []string{}, "Tags para o snippet")
}
