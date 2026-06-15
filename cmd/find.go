package cmd

import (
	"fmt"
	"log"
	"os"
	"snippet-cli/db"
	"text/tabwriter"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

var findCmd = &cobra.Command{
	Use:   "find [termo]",
	Short: "Procura um snippet e copia o primeiro resultado",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		term := "%" + args[0] + "%"

		// Procura no título, conteúdo ou nome da tag
		query := `
			SELECT DISTINCT s.id, s.title, s.content 
			FROM snippets s
			LEFT JOIN snippet_tags st ON s.id = st.snippet_id
			LEFT JOIN tags t ON st.tag_id = t.id
			WHERE (s.title LIKE ? OR s.content LIKE ? OR t.name LIKE ?) AND s.deleted_at IS NULL
			ORDER BY s.created_at DESC
		`

		rows, err := db.DB.Query(query, term, term, term)
		if err != nil {
			log.Fatalf("Erro na pesquisa: %v", err)
		}
		defer rows.Close()

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tTÍTULO\tCOMANDO")
		fmt.Fprintln(w, "--\t------\t-------")

		count := 0
		var firstContent string

		for rows.Next() {
			var id, title, content string
			if err := rows.Scan(&id, &title, &content); err != nil {
				log.Fatal(err)
			}

			if title == "" {
				title = "-"
			}
			if count == 0 {
				firstContent = content
			} // Guarda o primeiro para copiar

			fmt.Fprintf(w, "%s\t%s\t%s\n", id[:8], title, content)
			count++
		}
		w.Flush()

		if count == 0 {
			fmt.Println("\n Nenhum snippet encontrado.")
			return
		}

		// Copia o primeiro resultado para o Clipboard
		err = clipboard.WriteAll(firstContent)
		if err == nil {
			fmt.Printf("\n📋 Copiado para a área de transferência: %s\n", firstContent)
		}
	},
}

func init() {
	rootCmd.AddCommand(findCmd)
}
