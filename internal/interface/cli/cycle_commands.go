package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"
)

func splitFileArgs(raw []string) []string {
	var out []string
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ";") {
			p := strings.TrimSpace(part)
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func registerCycleAndChangesCommands(root *cobra.Command) {
	var strictFlag bool
	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Verifica consistência causal do backlog (replay de LEGs vs situacao-atual.md)",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			res, msg, err := c.ValidateService.Validate(strictFlag)
			if IsOutputJSON() {
				PrintResult(msg, res)
				return err
			}
			PrintResult(msg)
			return err
		},
	}
	validateCmd.Flags().BoolVar(&strictFlag, "strict", false, "Falha com erro se houver inconsistência")
	root.AddCommand(validateCmd)

	var pendingAll bool
	pendingCmd := &cobra.Command{
		Use:   "pending",
		Short: "Lista os trecho-diffs pendentes do change-set atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.ChangesService.Pending(pendingAll)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	pendingCmd.Flags().BoolVarP(&pendingAll, "all", "a", false, "Lista todos os trecho-diffs do change-set atual")
	root.AddCommand(pendingCmd)

	var applyAll bool
	applyCmd := &cobra.Command{
		Use:   "apply",
		Short: "Aplica o trecho-diff atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.ChangesService.Apply(applyAll)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	applyCmd.Flags().BoolVarP(&applyAll, "all", "a", false, "Aplica todos os trecho-diffs do change-set atual")
	root.AddCommand(applyCmd)

	var discardAll bool
	discardCmd := &cobra.Command{
		Use:   "discard",
		Short: "Descarta o trecho-diff atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.ChangesService.Discard(discardAll)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	discardCmd.Flags().BoolVarP(&discardAll, "all", "a", false, "Descarta todos os trecho-diffs do change-set atual")
	root.AddCommand(discardCmd)

	var initPrompt string
	var initFiles []string
	var initGuided bool
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Inicializa o projeto MEDE ou reconstrói o estado local",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.StartInit(context.Background(), initPrompt, splitFileArgs(initFiles), initGuided, false)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	initCmd.Flags().StringVarP(&initPrompt, "prompt", "p", "", "Prompt inicial do usuário")
	initCmd.Flags().StringArrayVarP(&initFiles, "file", "f", nil, "Anexa um arquivo ou diretório ao contexto do init")
	initCmd.Flags().BoolVar(&initGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	root.AddCommand(initCmd)

	var cyclePrompt string
	var cycleFiles []string
	var cycleGuided, cycleAuto bool
	cycleCmd := &cobra.Command{
		Use:   "cycle",
		Short: "Inicia o próximo ciclo metodológico",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.StartCycle(context.Background(), cyclePrompt, splitFileArgs(cycleFiles), cycleGuided, cycleAuto)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	cycleCmd.Flags().StringVarP(&cyclePrompt, "prompt", "p", "", "Prompt do ciclo")
	cycleCmd.Flags().StringArrayVarP(&cycleFiles, "file", "f", nil, "Anexa um arquivo ou diretório ao contexto do ciclo")
	cycleCmd.Flags().BoolVar(&cycleGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	cycleCmd.Flags().BoolVarP(&cycleAuto, "auto-approve", "a", false, "Ativa loop automático de aprovação")
	root.AddCommand(cycleCmd)

	var approveAll, approveGuided bool
	approveCmd := &cobra.Command{
		Use:   "approve",
		Short: "Aprova e aplica o change-set da fase atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.Approve(context.Background(), approveAll, approveGuided)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	approveCmd.Flags().BoolVarP(&approveAll, "all", "a", false, "Aprova automaticamente todas as fases seguintes")
	approveCmd.Flags().BoolVar(&approveGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	root.AddCommand(approveCmd)

	var rejectAll, rejectGuided bool
	rejectCmd := &cobra.Command{
		Use:   "reject",
		Short: "Rejeita o change-set da fase atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.Reject(context.Background(), rejectAll, rejectGuided)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	rejectCmd.Flags().BoolVarP(&rejectAll, "all", "a", false, "Rejeita automaticamente todas as fases seguintes")
	rejectCmd.Flags().BoolVar(&rejectGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	root.AddCommand(rejectCmd)

	var refinePrompt string
	var refineFiles []string
	var refineGuided bool
	refineCmd := &cobra.Command{
		Use:   "refine",
		Short: "Refina o change-set da fase atual do ciclo",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.Refine(context.Background(), refinePrompt, splitFileArgs(refineFiles), refineGuided)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	refineCmd.Flags().StringVarP(&refinePrompt, "prompt", "p", "", "Prompt de refinamento")
	refineCmd.Flags().StringArrayVarP(&refineFiles, "file", "f", nil, "Anexa um arquivo ou diretório ao contexto do refinamento")
	refineCmd.Flags().BoolVar(&refineGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	root.AddCommand(refineCmd)

	root.AddCommand(&cobra.Command{
		Use:   "reset",
		Short: "Reinicia a fase atual, descartando a proposta corrente",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.CycleService.Reset(context.Background())
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	})

	var retryGuided bool
	retryCmd := &cobra.Command{
		Use:   "retry",
		Short: "Repete a geração da fase atual após erro da LLM",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			res, err := c.CycleService.Retry(context.Background(), retryGuided)
			if err != nil {
				return err
			}
			if res.GuidedPrompt != nil {
				PrintResult(res.Text, res)
			} else {
				PrintResult(res.Text)
			}
			return nil
		},
	}
	retryCmd.Flags().BoolVar(&retryGuided, "guided", false, "Força modo guiado sem chamar LLM externa")
	root.AddCommand(retryCmd)

	root.AddCommand(&cobra.Command{
		Use:   "commit",
		Short: "Finaliza o ciclo, mantendo todas as alterações aprovadas",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.CycleService.Commit()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "rollback",
		Short: "Cancela o ciclo, restaurando o snapshot inicial",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			out, err := c.CycleService.Rollback()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	})
}
