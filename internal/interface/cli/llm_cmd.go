package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func registerLlmCommands(root *cobra.Command) {
	llmCmd := &cobra.Command{
		Use:   "llm",
		Short: "Inspeciona a configuração de LLM atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.LlmService.Dashboard()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}

	var testPrompt string
	testCmd := &cobra.Command{
		Use:   "test",
		Short: "Executa um prompt de teste isolado na LLM",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.LlmService.Test(context.Background(), testPrompt)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	testCmd.Flags().StringVarP(&testPrompt, "prompt", "p", "", "Prompt para o teste da LLM")
	llmCmd.AddCommand(testCmd)

	var loginProvider, loginToken string
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Armazena token OAuth/credencial no cofre local (~/.mede/keys.json)",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			tok := strings.TrimSpace(loginToken)
			if tok == "" {
				fmt.Print("Cole o token OAuth para " + loginProvider + ": ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					tok = strings.TrimSpace(scanner.Text())
				}
			}
			if tok == "" {
				return fmt.Errorf("token não informado")
			}
			if err := c.LlmService.SaveOAuthToken(loginProvider, tok); err != nil {
				return err
			}
			PrintResult(fmt.Sprintf("Token salvo com segurança no cofre local para %s.", loginProvider))
			return nil
		},
	}
	loginCmd.Flags().StringVar(&loginProvider, "provider", "openrouter", "Provedor OAuth")
	loginCmd.Flags().StringVar(&loginToken, "token", "", "Token de acesso")
	llmCmd.AddCommand(loginCmd)

	var logoutProvider string
	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove as credenciais OAuth guardadas para o provider atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.LlmService.Logout(logoutProvider)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	logoutCmd.Flags().StringVar(&logoutProvider, "provider", "openrouter", "Provedor OAuth")
	llmCmd.AddCommand(logoutCmd)

	root.AddCommand(llmCmd)
}
