package cmd

import (
	"fmt"

	"github.com/iamkorun/gitclean/internal/config"
	"github.com/iamkorun/gitclean/internal/git"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show current configuration and protection rules",
	RunE:  runConfig,
}

func init() {
	rootCmd.AddCommand(configCmd)
}

func runConfig(cmd *cobra.Command, args []string) error {
	runner, err := git.NewRunner()
	if err != nil {
		return fmt.Errorf("initializing git: %w", err)
	}

	out, err := config.Show(runner.RepoDir())
	if err != nil {
		return fmt.Errorf("reading config: %w", err)
	}

	fmt.Print(out)
	return nil
}
