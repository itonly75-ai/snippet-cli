package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"snippet-cli/db"

	"github.com/spf13/cobra"
)

var (
	email    string
	password string
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Faz login na nuvem para sincronizar snippets",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Preparar os dados
		data := map[string]string{"email": email, "password": password}
		jsonData, _ := json.Marshal(data)

		// 2. Fazer o pedido à API
		resp, err := http.Post("http://localhost:8081/api/auth/login", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatalf("Erro ao contactar o servidor: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Fatalf("Falha no login. Verifique as credenciais.")
		}

		// 3. Ler o Token da resposta
		var result map[string]string
		body, _ := io.ReadAll(resp.Body)
		json.Unmarshal(body, &result)
		token := result["token"]

		// 4. Guardar o Token no SQLite local
		_, err = db.DB.Exec(`UPDATE sync_state SET token = ? WHERE id = 1`, token)
		if err != nil {
			log.Fatalf("Erro ao guardar o token localmente: %v", err)
		}

		fmt.Println("Login efetuado com sucesso! Já pode usar o 'snippet sync'.")
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
	loginCmd.Flags().StringVarP(&email, "email", "e", "", "O seu email")
	loginCmd.Flags().StringVarP(&password, "password", "p", "", "A sua password")
	loginCmd.MarkFlagRequired("email")
	loginCmd.MarkFlagRequired("password")
}
