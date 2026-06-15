package cmd

import (
	"fmt"
	"os"
	"snippet-cli/db"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "snippet",
	Short: "Gestor de Snippets CLI",
	Run: func(cmd *cobra.Command, args []string) {
		// Conta quantos snippets existem
		var count int
		db.DB.QueryRow(`SELECT COUNT(*) FROM snippets`).Scan(&count)

		asciiArt := `
   _____       _                  _   
  / ____|     (_)                | |  
 | (___  _ __  _ _ __  _ __   ___| |_ 
  \___ \| '_ \| | '_ \| '_ \ / _ \ __|
  ____) | | | | | |_) | |_) |  __/ |_ 
 |_____/|_| |_|_| .__/| .__/ \___|\__|
                | |   | |             
                |_|   |_|             
`
		fmt.Println(asciiArt)
		fmt.Println("🚀 Bem-vindo ao seu Gestor de Snippets Local-First!")
		fmt.Printf("📦 Tem %d snippet(s) guardado(s) localmente.\n\n", count)
		fmt.Println("Comandos úteis:")
		fmt.Println("  snippet save <comando> -t <titulo> --tag <tag>")
		fmt.Println("  snippet list")
		fmt.Println("  snippet find <termo>")
		fmt.Println("\nUse 'snippet --help' para mais informações.")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
