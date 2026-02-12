package tui

import (
	"fmt"
	"strings"

	gui "github.com/awesome-gocui/gocui"
)

// RenderStatusBar writes the status bar content.
func RenderStatusBar(v *gui.View, state *AppState) {
	v.Clear()

	// Line 1: Status info
	var parts []string

	// Mode badge
	if state.IsStashMode() {
		parts = append(parts, Colored(Theme.Magenta, Bold("STASH")))
	} else if state.BranchMode == "unmerged" {
		parts = append(parts, Colored(Theme.Yellow, Bold("UNMERGED")))
	} else {
		parts = append(parts, Colored(Theme.Green, "MERGED"))
	}

	// Base branch badge
	if !state.IsStashMode() {
		baseBadge := Colored(Theme.FgDim, "base_branch:") + " " + Colored(Theme.Cyan, Bold(state.BaseBranch))
		parts = append(parts, baseBadge)
	}

	// Selected count
	var sel, total int
	var itemLabel string
	if state.IsStashMode() {
		sel = state.SelectedStashCount()
		total = len(state.Stashes)
		itemLabel = "stashes"
	} else {
		sel = state.SelectedCount()
		total = len(state.Branches)
		itemLabel = "branches"
	}
	countStr := fmt.Sprintf("%d/%d %s selected", sel, total, itemLabel)
	parts = append(parts, Colored(Theme.FgDefault, countStr))

	// Dry-run badge
	if state.DryRun {
		parts = append(parts, Colored(Theme.Yellow, Bold(" DRY-RUN ")))
	}

	fmt.Fprintln(v, "  "+strings.Join(parts, "  │  "))

	// Line 2: Action log
	if state.Message != "" {
		msgColor := Theme.Red
		if state.MessageIsOK {
			msgColor = Theme.Green
		}
		fmt.Fprintln(v, "  "+Colored(Theme.FgDim, ">")+
			" "+Colored(msgColor, state.Message))
	} else {
		fmt.Fprintln(v, "")
	}

	// Line 3: Filter indicator
	if state.HasActiveFilter() {
		fmt.Fprintf(v, "  %s %s  %s\n",
			Colored(Theme.Yellow, "filter:"),
			Colored(Theme.FgBright, fmt.Sprintf("/%s/", state.SearchQuery)),
			Colored(Theme.FgDim, "(Esc to clear)"))
	}

	// Line 4: Keybinding hints
	hints := []struct {
		key  string
		desc string
	}{
		{"↑↓", "navigate"},
		{"␣", "toggle"},
		{"a", "all"},
		{"n", "none"},
		{"/", "search"},
		{"Esc", "clear"},
		{"m", "mode"},
		{"s", "stash"},
		{"d", "dry-run"},
		{"⏎", "delete"},
		{"u", "undo"},
		{"?", "help"},
		{"q", "quit"},
	}

	var hintParts []string
	for _, h := range hints {
		hintParts = append(hintParts, fmt.Sprintf("%s %s",
			Colored(Theme.Blue, h.key),
			Colored(Theme.FgDim, h.desc)))
	}
	fmt.Fprintln(v, "  "+strings.Join(hintParts, "  "))
}
