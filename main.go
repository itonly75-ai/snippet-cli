package main

import (
	"snippet-cli/cmd"
	"snippet-cli/db"
)

func main() {
	// Inicializa o SQLite antes de correr qualquer comando
	db.InitDB()
	defer db.DB.Close()

	// Executa a CLI
	cmd.Execute()
}
