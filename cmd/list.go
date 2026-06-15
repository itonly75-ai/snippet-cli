package cmd

import (
	"fmt"
	"log"
	"os"
	"snippet-cli/db"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lista todos os snippets guardados",
	Run: func(cmd *cobra.Command, args []string) {
		// Vamos buscar os snippets ordenados do mais recente para o mais antigo
		query := `SELECT id, title, content FROM snippets WHERE deleted_at IS NULL ORDER BY created_at DESC`
		rows, err := db.DB.Query(query)
		if err != nil {
			log.Fatalf("Erro ao procurar snippets: %v", err)
		}
		defer rows.Close()

		// O tabwriter ajuda a criar colunas perfeitamente alinhadas no terminal
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID (Curto)\tTÍTULO\tCOMANDO")
		fmt.Fprintln(w, "----------\t------\t-------")

		count := 0
		for rows.Next() {
			var id, title, content string
			if err := rows.Scan(&id, &title, &content); err != nil {
				log.Fatal(err)
			}

			// Mostrar apenas os primeiros 8 caracteres do UUID para a tabela ficar limpa
			shortID := id
			if len(id) > 8 {
				shortID = id[:8]
			}

			// Se não tiver título, mostramos um traço
			if title == "" {
				title = "-"
			}

			fmt.Fprintf(w, "%s\t%s\t%s\n", shortID, title, content)
			count++
		}

		w.Flush() // Imprime a tabela no ecrã

		if count == 0 {
			fmt.Println("Nenhum snippet encontrado. Use 'snippet save' para adicionar um.")
		} else {
			fmt.Printf("\nTotal: %d snippet(s)\n", count)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
