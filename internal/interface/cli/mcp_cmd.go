package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// ServerStarter decouples cli -> mcp to avoid import cycles.
var MCPServeFunc func(ctx context.Context, version, projectRoot string) error

func registerMCPCommand(root *cobra.Command, version string) {
	mcpCmd := &cobra.Command{
		Use:   "mcp",
		Short: "Inicia o servidor MCP (Model Context Protocol) sobre stdin/stdout",
		RunE: func(cmd *cobra.Command, args []string) error {
			if MCPServeFunc == nil {
				return nil
			}
			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()
			cwd, _ := os.Getwd()
			return MCPServeFunc(ctx, version, cwd)
		},
	}
	addMCPInstallSubcommand(mcpCmd)
	root.AddCommand(mcpCmd)
}
