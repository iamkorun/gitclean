package cmd

import (
	"fmt"
	"os"

	"github.com/iamkorun/gitclean/internal/tui"
	"github.com/spf13/cobra"
)

var (
	verbose bool
	dryRun  bool
	noColorFlag bool

	appVersion = "dev"
	appCommit  = "none"
)

// SetVersionInfo sets the version and commit hash from build ldflags.
func SetVersionInfo(version, commit string) {
	appVersion = version
	appCommit = commit
}

var rootCmd = &cobra.Command{
	Use:   "gitclean",
	Short: "Interactive Git branch cleaner TUI",
	Long:  "gitclean — delete stale merged branches (local + remote) with an interactive TUI.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if noColorFlag {
			tui.SetNoColor(true)
		}
	},
	// Default command: run clean
	RunE: func(cmd *cobra.Command, args []string) error {
		return runClean(cmd, args)
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "show what would be deleted without doing it")
	rootCmd.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "disable colors")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
