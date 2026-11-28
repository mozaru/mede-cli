package cli

import (
	"github.com/spf13/cobra"
)

func registerBaseCommands(root *cobra.Command) {
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Mostra o estado atual do projeto",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.StatusService.ShowStatus()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	root.AddCommand(statusCmd)

	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Mostra a configuração atual do MEDE",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.ConfigService.Show()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}

	configCmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Cria o arquivo mede.config.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.ConfigService.Init()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	})

	configCmd.AddCommand(&cobra.Command{
		Use:   "apply",
		Short: "Aplica alterações manuais feitas na configuração",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.ConfigService.Apply()
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	})
	root.AddCommand(configCmd)

	var filesBackup bool
	filesCmd := &cobra.Command{
		Use:   "files",
		Short: "Lista os arquivos modificados no ciclo atual",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.FilesService.List(filesBackup)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	filesCmd.Flags().BoolVarP(&filesBackup, "backup", "b", false, "Mostra os arquivos do snapshot inicial em vez dos atuais")
	root.AddCommand(filesCmd)

	var catBackup bool
	catCmd := &cobra.Command{
		Use:   "cat <file>",
		Short: "Mostra o conteúdo completo do arquivo no ciclo atual",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.FilesService.Cat(args[0], catBackup)
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	catCmd.Flags().BoolVarP(&catBackup, "backup", "b", false, "Mostra a versão do snapshot inicial em vez da atual")
	root.AddCommand(catCmd)

	diffCmd := &cobra.Command{
		Use:   "diff <file>",
		Short: "Mostra o diff do arquivo no ciclo atual",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := NewContainer("")
			if err != nil {
				return err
			}
			defer c.Close()

			out, err := c.FilesService.Diff(args[0])
			if err != nil {
				return err
			}
			PrintResult(out)
			return nil
		},
	}
	root.AddCommand(diffCmd)
}
