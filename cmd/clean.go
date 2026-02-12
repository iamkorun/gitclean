package cmd

import (
	"fmt"
	"os"

	"github.com/iamkorun/gitclean/internal/config"
	"github.com/iamkorun/gitclean/internal/git"
	"github.com/iamkorun/gitclean/internal/tui"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Launch interactive TUI to clean merged branches",
	RunE:  runClean,
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}

func runClean(cmd *cobra.Command, args []string) error {
	runner, err := git.NewRunner()
	if err != nil {
		return fmt.Errorf("initializing git: %w", err)
	}

	// Create default .gitclean.yml if it doesn't exist
	if created, err := config.InitRepoConfig(runner.RepoDir()); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: creating config: %v\n", err)
	} else if created {
		fmt.Println("Created .gitclean.yml with default settings")
	}

	cfg, err := config.Load(runner.RepoDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: loading config: %v (using defaults)\n", err)
		cfg = config.DefaultConfig()
	}

	baseBranch := cfg.Settings.BaseBranch

	// Verify base branch exists
	if _, err := runner.BranchSHA(baseBranch); err != nil {
		// Try "master" as fallback
		if baseBranch == "main" {
			if _, err2 := runner.BranchSHA("master"); err2 == nil {
				baseBranch = "master"
			}
		}
	}

	spin := tui.NewSpinner(fmt.Sprintf("Scanning branches merged into %s...", baseBranch))

	// Gather local merged branches
	branches, err := runner.ListMergedBranches(baseBranch, cfg.Protected)
	if err != nil {
		spin.Stop()
		return fmt.Errorf("listing merged branches: %w", err)
	}

	// Gather remote merged branches if configured
	if cfg.Settings.IncludeRemote {
		remoteBranches, err := runner.ListRemoteMergedBranches(baseBranch, cfg.Protected)
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: listing remote branches: %v\n", err)
			}
		} else {
			branches = append(branches, remoteBranches...)
		}
	}

	// Filter by minimum age
	if cfg.Settings.MinAgeDays > 0 {
		var filtered []git.Branch
		for _, b := range branches {
			if b.DaysSinceMerge() >= cfg.Settings.MinAgeDays {
				filtered = append(filtered, b)
			}
		}
		branches = filtered
	}

	spin.Stop()

	if verbose {
		fmt.Printf("Found %d merged branches\n", len(branches))
	}

	// Non-interactive dry-run mode
	if dryRun {
		fmt.Printf("Would delete %d branches:\n", len(branches))
		for _, b := range branches {
			loc := "local"
			if b.IsRemote {
				loc = fmt.Sprintf("remote (%s)", b.Remote)
			}
			fmt.Printf("  - %s [%s] merged %s\n", b.Name, loc, b.MergedAgo())
		}
		return nil
	}

	// Launch TUI
	return tui.Run(branches, cfg, runner, baseBranch)
}
