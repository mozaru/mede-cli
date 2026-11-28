package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// BuildRootCommand constructs the Cobra command tree shared between one-shot
// CLI invocations and the interactive REPL.
func BuildRootCommand(version, buildTime string) *cobra.Command {
	var jsonFlag bool
	var replFlag bool

	root := &cobra.Command{
		Use:           "mede-cli",
		Short:         "MEDE CLI — Evolução documental causal supervisionada",
		Long:          fmt.Sprintf("MEDE CLI\nVersão: %s\nBuild: %s", version, buildTime),
		Version:       fmt.Sprintf("%s (Build: %s)", version, buildTime),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			SetOutputJSON(jsonFlag)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if replFlag {
				return cmd.Help()
			}
			return cmd.Help()
		},
	}

	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Emite a saída em JSON (para uso em scripts)")
	root.Flags().BoolVar(&replFlag, "repl", false, "Inicia o console interativo (REPL)")

	registerBaseCommands(root)
	registerCycleAndChangesCommands(root)
	registerSubmitCommand(root)
	registerMCPCommand(root, version)

	return root
}

func Execute(version, buildTime string) int {
	root := BuildRootCommand(version, buildTime)
	if err := root.Execute(); err != nil {
		return HandleError(err)
	}
	return 0
}
