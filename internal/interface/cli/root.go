package cli

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mozaru/mede-cli/internal/application/services"
	"github.com/mozaru/mede-cli/internal/interface/tui"
	"github.com/mozaru/mede-cli/internal/shared"
	"github.com/spf13/cobra"
)

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// BuildRootCommand constructs the Cobra command tree shared between one-shot
// CLI invocations and the interactive REPL.
func BuildRootCommand(version, buildTime string) *cobra.Command {
	var jsonFlag bool
	var replFlag bool
	var envFileFlag string

	root := &cobra.Command{
		Use:           "mede-cli",
		Short:         "MEDE CLI — Evolução documental causal supervisionada",
		Long:          fmt.Sprintf("MEDE CLI\nVersão: %s\nBuild: %s", version, buildTime),
		Version:       fmt.Sprintf("%s (Build: %s)", version, buildTime),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			SetOutputJSON(jsonFlag)
			cwd, _ := os.Getwd()
			shared.LoadEnvFiles(cwd, envFileFlag)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if replFlag || !isTerminal(os.Stdout) {
				return StartRepl(version, buildTime, os.Stdin, os.Stdout)
			}
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()
			_, _ = c.Reconstructor.Reconstruct()
			vm, err := c.TuiViewModelSvc.Load()
			if err != nil {
				return err
			}
			m := tui.NewModel(vm, tui.ActionCallbacks{
				Reload: func() (*services.TuiViewModel, error) {
					return c.TuiViewModelSvc.Load()
				},
				ApplyAll: func() error {
					_, err := c.ChangesService.Apply(true)
					return err
				},
				DiscardAll: func() error {
					_, err := c.ChangesService.Discard(true)
					return err
				},
				Approve: func() error {
					_, err := c.CycleService.Approve(context.Background(), false, true)
					return err
				},
				Reject: func() error {
					_, err := c.CycleService.Reject(context.Background(), false, true)
					return err
				},
			})
			_, err = tea.NewProgram(m).Run()
			return err
		},
	}

	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Emite a saída em JSON (para uso em scripts)")
	root.PersistentFlags().StringVar(&envFileFlag, "env-file", "", "Arquivo .env customizado (prioritário sobre .env.mede e .env)")
	root.Flags().BoolVar(&replFlag, "repl", false, "Inicia o console interativo (REPL)")

	registerBaseCommands(root)
	registerCycleAndChangesCommands(root)
	registerSubmitCommand(root)
	registerMCPCommand(root, version)
	registerLlmCommands(root)
	registerCheckCommand(root, version)
	registerDoctorCommand(root, version)
	registerUpdateCommand(root, version)

	return root
}

func Execute(version, buildTime string) int {
	root := BuildRootCommand(version, buildTime)
	if err := root.Execute(); err != nil {
		return HandleError(err)
	}
	return 0
}
