package cmd

import (
	"fmt"

	"github.com/iamkorun/gitclean/internal/git"
	"github.com/iamkorun/gitclean/internal/history"
	"github.com/spf13/cobra"
)

var undoCmd = &cobra.Command{
	Use:   "undo",
	Short: "Restore branches deleted in the last cleanup",
	RunE:  runUndo,
}

func init() {
	rootCmd.AddCommand(undoCmd)
}

func runUndo(cmd *cobra.Command, args []string) error {
	rec := history.LastRecord()
	if rec == nil {
		fmt.Println("No deletion history found. Nothing to undo.")
		return nil
	}

	runner, err := git.NewRunner()
	if err != nil {
		return fmt.Errorf("initializing git: %w", err)
	}

	fmt.Printf("Restoring %d branches from %s...\n", len(rec.Deleted), rec.Timestamp.Format("2006-01-02 15:04"))

	restored := 0
	for _, entry := range rec.Deleted {
		var err error
		if entry.WasRemote {
			err = runner.RestoreRemoteBranch(entry.Remote, entry.Name, entry.SHA)
		} else {
			err = runner.RestoreLocalBranch(entry.Name, entry.SHA)
		}

		if err != nil {
			fmt.Printf("  Failed to restore %s: %v\n", entry.Name, err)
		} else {
			loc := "local"
			if entry.WasRemote {
				loc = fmt.Sprintf("remote (%s)", entry.Remote)
			}
			fmt.Printf("  Restored %s [%s]\n", entry.Name, loc)
			restored++
		}
	}

	fmt.Printf("\nRestored %d/%d branches.\n", restored, len(rec.Deleted))
	return nil
}
