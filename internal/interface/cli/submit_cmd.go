package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func registerSubmitCommand(root *cobra.Command) {
	var filePath string
	var useStdin bool
	var inlineContent string
	var autoApprove bool

	submitCmd := &cobra.Command{
		Use:   "submit",
		Short: "Submete a proposta gerada pela LLM hospedeira para a fase atual (Modo Guiado sem API Key)",
		RunE: func(cmd *cobra.Command, args []string) error {
			var raw string
			switch {
			case strings.TrimSpace(inlineContent) != "":
				raw = inlineContent
			case strings.TrimSpace(filePath) != "":
				b, err := os.ReadFile(filePath)
				if err != nil {
					return fmt.Errorf("erro ao ler arquivo de proposta %q: %w", filePath, err)
				}
				raw = string(b)
			case useStdin:
				b, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("erro ao ler stdin: %w", err)
				}
				raw = string(b)
			default:
				return fmt.Errorf("informe a proposta via -f <arquivo>, --stdin ou -c <conteudo>")
			}

			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			res, err := c.CycleService.SubmitProposal(context.Background(), raw, autoApprove)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text, res)
			}
			return nil
		},
	}

	submitCmd.Flags().StringVarP(&filePath, "file", "f", "", "Arquivo contendo a resposta da LLM")
	submitCmd.Flags().BoolVar(&useStdin, "stdin", false, "Lê a resposta da LLM via stdin")
	submitCmd.Flags().StringVarP(&inlineContent, "content", "c", "", "Conteúdo da resposta da LLM inline")
	submitCmd.Flags().BoolVarP(&autoApprove, "all", "a", false, "Aprova automaticamente e avança para a próxima fase em loop")
	root.AddCommand(submitCmd)
}
