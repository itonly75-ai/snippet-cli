package cmd

import (
	"fmt"
	"log"
	"snippet-cli/db"
	"time"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Apaga um snippet",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		now := time.Now().UTC().Format(time.RFC3339)

		// Usamos LIKE para permitir apagar usando apenas os primeiros caracteres do ID (ex: snippet delete e3d5)
		res, err := db.DB.Exec(`UPDATE snippets SET deleted_at = ?, updated_at = ? WHERE id LIKE ? AND deleted_at IS NULL`, now, now, id+"%")
		if err != nil {
			log.Fatalf("Erro ao apagar: %v", err)
		}

		rows, _ := res.RowsAffected()
		if rows == 0 {
			fmt.Println("Snippet não encontrado ou já apagado.")
		} else {
			fmt.Println("🗑️ Snippet apagado com sucesso! (Será removido da nuvem no próximo sync)")
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
