package tui

import (
	"fmt"

	gui "github.com/awesome-gocui/gocui"
)

// RenderFileChanges writes file change details into the file changes panel.
func RenderFileChanges(v *gui.View, state *AppState) {
	v.Clear()

	hasItem := false
	if state.IsStashMode() {
		hasItem = state.CurrentStash() != nil
	} else {
		hasItem = state.CurrentBranch() != nil
	}
	if !hasItem {
		fmt.Fprintln(v, "")
		label := "branch"
		if state.IsStashMode() {
			label = "stash"
		}
		fmt.Fprintln(v, Colored(Theme.FgDim, fmt.Sprintf("  No %s selected", label)))
		return
	}

	if len(state.FileChanges) == 0 {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, Colored(Theme.FgDim, "  No file changes"))
		return
	}

	// Summary line
	totalIns, totalDel := 0, 0
	for _, fc := range state.FileChanges {
		totalIns += fc.Insertions
		totalDel += fc.Deletions
	}

	summary := fmt.Sprintf("  %d files changed  %s  %s",
		len(state.FileChanges),
		Colored(Theme.Green, fmt.Sprintf("+%d", totalIns)),
		Colored(Theme.Red, fmt.Sprintf("-%d", totalDel)))
	fmt.Fprintln(v, summary)
	fmt.Fprintln(v, "")

	// File list with scroll
	_, height := v.Size()
	visibleLines := height - 2 // minus summary + blank line
	if visibleLines < 1 {
		visibleLines = 1
	}

	end := state.FileScrollOffset + visibleLines
	if end > len(state.FileChanges) {
		end = len(state.FileChanges)
	}

	for i := state.FileScrollOffset; i < end; i++ {
		fc := state.FileChanges[i]

		// Status color
		var statusStr string
		switch fc.Status {
		case "A":
			statusStr = Colored(Theme.Green, "A")
		case "M":
			statusStr = Colored(Theme.Yellow, "M")
		case "D":
			statusStr = Colored(Theme.Red, "D")
		case "R":
			statusStr = Colored(Theme.Cyan, "R")
		default:
			statusStr = Colored(Theme.FgDim, fc.Status)
		}

		// Stats
		stats := ""
		if fc.Insertions > 0 || fc.Deletions > 0 {
			stats = fmt.Sprintf(" %s %s",
				Colored(Theme.Green, fmt.Sprintf("+%d", fc.Insertions)),
				Colored(Theme.Red, fmt.Sprintf("-%d", fc.Deletions)))
		}

		path := fc.Path
		if fc.Status == "R" && fc.OldPath != "" {
			path = fc.OldPath + " → " + fc.Path
		}

		fmt.Fprintf(v, "  %s  %s%s\n", statusStr, Colored(Theme.FgDefault, path), stats)
	}

	// Scroll indicator
	if len(state.FileChanges) > visibleLines {
		pct := 0
		if len(state.FileChanges)-visibleLines > 0 {
			pct = state.FileScrollOffset * 100 / (len(state.FileChanges) - visibleLines)
		}
		fmt.Fprintf(v, "\n  %s", Colored(Theme.FgDim, fmt.Sprintf("─── %d%% ───", pct)))
	}
}
