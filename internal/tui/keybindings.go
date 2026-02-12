package tui

import (
	"fmt"
	"sort"
	"strings"

	gui "github.com/awesome-gocui/gocui"
	gitpkg "github.com/iamkorun/gitclean/internal/git"
	"github.com/iamkorun/gitclean/internal/history"
)

// SetKeybindings registers all TUI keybindings.
func SetKeybindings(g *gui.Gui, state *AppState) error {
	bindings := []struct {
		viewName string
		key      interface{}
		mod      gui.Modifier
		handler  func(*gui.Gui, *gui.View) error
	}{
		// Global
		{"", gui.KeyCtrlC, gui.ModNone, quit},
		{"", 'q', gui.ModNone, quitOrCloseOverlay(state)},
		{"", '?', gui.ModNone, toggleHelp(state)},

		// Branch list navigation
		{viewBranchList, gui.KeyArrowUp, gui.ModNone, moveUp(state)},
		{viewBranchList, gui.KeyArrowDown, gui.ModNone, moveDown(state)},
		{viewBranchList, 'k', gui.ModNone, moveUp(state)},
		{viewBranchList, 'j', gui.ModNone, moveDown(state)},
		{viewBranchList, gui.KeyPgup, gui.ModNone, pageUp(state)},
		{viewBranchList, gui.KeyPgdn, gui.ModNone, pageDown(state)},
		{viewBranchList, 'g', gui.ModNone, moveToTop(state)},
		{viewBranchList, 'G', gui.ModNone, moveToBottom(state)},
		{viewBranchList, gui.KeyHome, gui.ModNone, moveToTop(state)},
		{viewBranchList, gui.KeyEnd, gui.ModNone, moveToBottom(state)},

		// Mouse scroll — branch list + preview scroll the branch cursor
		{viewBranchList, gui.MouseWheelUp, gui.ModNone, moveUp(state)},
		{viewBranchList, gui.MouseWheelDown, gui.ModNone, moveDown(state)},
		{viewPreview, gui.MouseWheelUp, gui.ModNone, moveUp(state)},
		{viewPreview, gui.MouseWheelDown, gui.ModNone, moveDown(state)},
		{"", gui.MouseWheelUp, gui.ModNone, moveUp(state)},
		{"", gui.MouseWheelDown, gui.ModNone, moveDown(state)},

		// File changes panel scroll
		{viewFileChanges, gui.KeyArrowUp, gui.ModNone, fileScrollUp(state)},
		{viewFileChanges, gui.KeyArrowDown, gui.ModNone, fileScrollDown(state)},
		{viewFileChanges, 'k', gui.ModNone, fileScrollUp(state)},
		{viewFileChanges, 'j', gui.ModNone, fileScrollDown(state)},
		{viewFileChanges, gui.MouseWheelUp, gui.ModNone, fileScrollUp(state)},
		{viewFileChanges, gui.MouseWheelDown, gui.ModNone, fileScrollDown(state)},

		// Selection
		{viewBranchList, gui.KeySpace, gui.ModNone, toggleSelection(state)},
		{viewBranchList, 'a', gui.ModNone, selectAll(state)},
		{viewBranchList, 'n', gui.ModNone, deselectAll(state)},

		// Panel switch (3-panel cycle)
		{viewBranchList, gui.KeyTab, gui.ModNone, switchPanel(state)},
		{viewPreview, gui.KeyTab, gui.ModNone, switchPanel(state)},
		{viewFileChanges, gui.KeyTab, gui.ModNone, switchPanel(state)},

		// Branch mode toggle
		{viewBranchList, 'm', gui.ModNone, toggleBranchMode(state)},
		{viewBranchList, 's', gui.ModNone, toggleStashMode(state)},

		// Search
		{viewBranchList, '/', gui.ModNone, enterSearch(state)},
		{viewBranchList, gui.KeyEsc, gui.ModNone, clearFilter(state)},

		// Actions
		{viewBranchList, 'd', gui.ModNone, toggleDryRun(state)},
		{viewBranchList, gui.KeyEnter, gui.ModNone, confirmDelete(state)},
		{viewBranchList, 'u', gui.ModNone, undoLast(state)},

		// Confirm dialog
		{viewConfirm, 'y', gui.ModNone, executeDelete(state)},
		{viewConfirm, gui.KeyEnter, gui.ModNone, executeDelete(state)},
		{viewConfirm, 'n', gui.ModNone, cancelConfirm(state)},
		{viewConfirm, gui.KeyEsc, gui.ModNone, cancelConfirm(state)},

		// Search view
		{viewSearch, gui.KeyEnter, gui.ModNone, confirmSearch(state)},
		{viewSearch, gui.KeyEsc, gui.ModNone, cancelSearch(state)},
		{viewSearch, gui.KeyBackspace, gui.ModNone, searchBackspace(state)},
		{viewSearch, gui.KeyBackspace2, gui.ModNone, searchBackspace(state)},

		// Help overlay
		{viewHelp, '?', gui.ModNone, toggleHelp(state)},
		{viewHelp, gui.KeyEsc, gui.ModNone, toggleHelp(state)},
		{viewHelp, 'q', gui.ModNone, toggleHelp(state)},
	}

	for _, b := range bindings {
		if err := g.SetKeybinding(b.viewName, b.key, b.mod, b.handler); err != nil {
			return fmt.Errorf("setting keybinding: %w", err)
		}
	}

	// Bind printable characters for search input
	for r := rune(32); r <= rune(126); r++ {
		ch := r
		if err := g.SetKeybinding(viewSearch, ch, gui.ModNone, searchType(state, ch)); err != nil {
			return fmt.Errorf("setting search keybinding: %w", err)
		}
	}

	return nil
}

func quit(g *gui.Gui, v *gui.View) error {
	return gui.ErrQuit
}

func quitOrCloseOverlay(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.ShowHelp {
			state.ShowHelp = false
			g.SetCurrentView(viewBranchList)
			return nil
		}
		if state.ShowConfirm {
			state.ShowConfirm = false
			g.SetCurrentView(viewBranchList)
			return nil
		}
		return gui.ErrQuit
	}
}

func moveUp(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.MoveUp()
		return nil
	}
}

func moveDown(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.MoveDown()
		return nil
	}
}

func pageUp(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.PageUp()
		return nil
	}
}

func pageDown(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.PageDown()
		return nil
	}
}

func moveToTop(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.MoveToTop()
		return nil
	}
}

func moveToBottom(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.MoveToBottom()
		return nil
	}
}

func toggleSelection(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.IsStashMode() {
			state.ToggleCurrentStash()
			sel := state.SelectedStashCount()
			if sel == 0 {
				state.Message = ""
			} else {
				state.Message = fmt.Sprintf("%d stash(es) selected", sel)
				state.MessageIsOK = true
			}
			return nil
		}
		state.ToggleCurrent()
		state.SyncSelectionToAll()
		sel := state.SelectedCount()
		if sel == 0 {
			state.Message = ""
		} else {
			state.Message = fmt.Sprintf("%d branch(es) selected", sel)
			state.MessageIsOK = true
		}
		return nil
	}
}

func selectAll(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.IsStashMode() {
			state.SelectAllStashes()
			state.Message = fmt.Sprintf("Selected all %d stashes", len(state.Stashes))
			state.MessageIsOK = true
			return nil
		}
		state.SelectAll()
		state.SyncSelectionToAll()
		state.Message = fmt.Sprintf("Selected all %d branches", len(state.Branches))
		state.MessageIsOK = true
		return nil
	}
}

func deselectAll(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.IsStashMode() {
			state.DeselectAllStashes()
			state.Message = "Deselected all stashes"
			state.MessageIsOK = true
			return nil
		}
		state.DeselectAll()
		state.SyncSelectionToAll()
		state.Message = "Deselected all branches"
		state.MessageIsOK = true
		return nil
	}
}

func switchPanel(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		switch state.ActivePanel {
		case viewBranchList:
			state.ActivePanel = viewPreview
			g.SetCurrentView(viewPreview)
		case viewPreview:
			state.ActivePanel = viewFileChanges
			g.SetCurrentView(viewFileChanges)
		default:
			state.ActivePanel = viewBranchList
			g.SetCurrentView(viewBranchList)
		}
		return nil
	}
}

func toggleDryRun(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.DryRun = !state.DryRun
		if state.DryRun {
			state.Message = dryRunSummary(state)
			state.MessageIsOK = true
		} else {
			state.Message = "Dry-run disabled"
			state.MessageIsOK = true
		}
		return nil
	}
}

func dryRunSummary(state *AppState) string {
	if state.IsStashMode() {
		sel := state.SelectedStashCount()
		if sel == 0 {
			return "[DRY-RUN] No stashes selected"
		}
		stashes := state.SelectedStashes()
		refs := make([]string, 0, len(stashes))
		for _, s := range stashes {
			refs = append(refs, s.Ref)
		}
		detail := strings.Join(refs, ", ")
		if len(detail) > 60 {
			detail = detail[:57] + "..."
		}
		return fmt.Sprintf("[DRY-RUN] Would drop %d stash(es): %s", sel, detail)
	}

	sel := state.SelectedCount()
	if sel == 0 {
		return "[DRY-RUN] No branches selected"
	}
	local, remote := 0, 0
	branches := state.SelectedBranches()
	names := make([]string, 0, len(branches))
	for _, b := range branches {
		if b.IsRemote {
			remote++
			names = append(names, b.Remote+"/"+b.Name)
		} else {
			local++
			names = append(names, b.Name)
		}
	}
	detail := strings.Join(names, ", ")
	if len(detail) > 60 {
		detail = detail[:57] + "..."
	}
	return fmt.Sprintf("[DRY-RUN] Would delete %d local + %d remote (%d total): %s", local, remote, sel, detail)
}

func toggleHelp(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.ShowHelp = !state.ShowHelp
		if !state.ShowHelp {
			g.SetCurrentView(viewBranchList)
		}
		return nil
	}
}

func confirmDelete(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.DryRun {
			state.Message = dryRunSummary(state) + " (press d to disable dry-run)"
			state.MessageIsOK = false
			return nil
		}
		if state.IsStashMode() {
			if state.SelectedStashCount() == 0 {
				return nil
			}
		} else {
			if state.SelectedCount() == 0 {
				return nil
			}
		}
		state.ShowConfirm = true
		return nil
	}
}

func cancelConfirm(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.ShowConfirm = false
		g.SetCurrentView(viewBranchList)
		return nil
	}
}

func executeDelete(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.ShowConfirm = false

		if state.IsStashMode() {
			return executeStashDrop(state, g)
		}

		selected := state.SelectedBranches()
		if len(selected) == 0 {
			return nil
		}

		// Save history before deletion
		var historyEntries []history.DeletedBranch
		for _, b := range selected {
			sha, err := state.GitRunner.BranchSHA(b.Name)
			if err != nil {
				sha = b.ShortSHA // fallback
			}
			historyEntries = append(historyEntries, history.DeletedBranch{
				Name:      b.Name,
				SHA:       sha,
				Remote:    b.Remote,
				WasRemote: b.IsRemote,
			})
		}

		if err := history.Save(historyEntries); err != nil {
			state.Message = fmt.Sprintf("Warning: could not save history: %v", err)
			state.MessageIsOK = false
		}

		// Execute deletions
		deleted := 0
		var errors []string
		for _, b := range selected {
			var err error
			if b.IsRemote {
				err = state.GitRunner.DeleteRemoteBranch(b.Remote, b.Name)
			} else if state.BranchMode == "unmerged" {
				err = state.GitRunner.ForceDeleteLocalBranch(b.Name)
			} else {
				err = state.GitRunner.DeleteLocalBranch(b.Name)
			}
			if err != nil {
				errors = append(errors, fmt.Sprintf("%s: %v", b.Name, err))
			} else {
				deleted++
			}
		}

		// Build set of successfully deleted branch names
		deletedSet := make(map[string]bool)
		for _, b := range selected {
			key := b.Name
			if b.IsRemote {
				key = b.Remote + "/" + key
			}
			failed := false
			for _, e := range errors {
				if fmt.Sprintf("%s:", b.Name) == e[:len(b.Name)+1] {
					failed = true
					break
				}
			}
			if !failed {
				deletedSet[key] = true
			}
		}

		// Remove deleted branches from both filtered and full lists
		state.Branches = filterOutDeleted(state.Branches, deletedSet)
		state.AllBranches = filterOutDeleted(state.AllBranches, deletedSet)
		state.InvalidateModeCache() // other mode lists are now stale

		// Fix cursor position
		if state.Cursor >= len(state.Branches) {
			state.Cursor = len(state.Branches) - 1
		}
		if state.Cursor < 0 {
			state.Cursor = 0
		}

		// Status message
		if len(errors) > 0 {
			state.Message = fmt.Sprintf("Deleted %d branches, %d failed", deleted, len(errors))
			state.MessageIsOK = false
		} else {
			state.Message = fmt.Sprintf("Deleted %d branches. Run `gitclean undo` to restore.", deleted)
			state.MessageIsOK = true
		}

		g.SetCurrentView(viewBranchList)
		return nil
	}
}

func clearFilter(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if !state.HasActiveFilter() {
			return nil
		}
		state.ClearFilter()
		state.Message = "Filter cleared"
		state.MessageIsOK = true
		return nil
	}
}

func enterSearch(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.SearchMode = true
		state.SearchQuery = ""
		state.ApplyFilter()
		return nil
	}
}

func confirmSearch(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.SearchMode = false
		if state.SearchQuery != "" {
			state.Message = fmt.Sprintf("Filter: %q (%d matches)", state.SearchQuery, len(state.Branches))
			state.MessageIsOK = true
		} else {
			state.Message = ""
		}
		g.SetCurrentView(viewBranchList)
		return nil
	}
}

func cancelSearch(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.SearchMode = false
		state.ClearFilter()
		state.Message = ""
		g.SetCurrentView(viewBranchList)
		return nil
	}
}

func searchType(state *AppState, ch rune) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.SearchQuery += string(ch)
		state.ApplyFilter()
		return nil
	}
}

func searchBackspace(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if len(state.SearchQuery) > 0 {
			state.SearchQuery = state.SearchQuery[:len(state.SearchQuery)-1]
			state.ApplyFilter()
		}
		return nil
	}
}

func toggleBranchMode(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		var target string
		switch state.BranchMode {
		case "merged":
			target = "unmerged"
		default: // "unmerged" or "stash"
			target = "merged"
		}

		if errMsg := state.SwitchMode(target); errMsg != "" {
			state.Message = fmt.Sprintf("Error: %s", errMsg)
			state.MessageIsOK = false
			return nil
		}

		state.Message = fmt.Sprintf("Switched to %s branches (%d found)", state.BranchMode, state.ItemCount())
		state.MessageIsOK = true
		return nil
	}
}

func fileScrollUp(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.FileScrollUp()
		return nil
	}
}

func fileScrollDown(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		state.FileScrollDown()
		return nil
	}
}

func undoLast(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		if state.IsStashMode() {
			state.Message = "Undo not available for stash drops"
			state.MessageIsOK = false
			return nil
		}
		rec := history.LastRecord()
		if rec == nil {
			state.Message = "No deletion history found"
			state.MessageIsOK = false
			return nil
		}

		restored := 0
		for _, entry := range rec.Deleted {
			var err error
			if entry.WasRemote {
				err = state.GitRunner.RestoreRemoteBranch(entry.Remote, entry.Name, entry.SHA)
			} else {
				err = state.GitRunner.RestoreLocalBranch(entry.Name, entry.SHA)
			}
			if err == nil {
				restored++
			}
		}

		state.Message = fmt.Sprintf("Restored %d/%d branches", restored, len(rec.Deleted))
		state.MessageIsOK = restored > 0
		return nil
	}
}

func toggleStashMode(state *AppState) func(*gui.Gui, *gui.View) error {
	return func(g *gui.Gui, v *gui.View) error {
		var target string
		if state.IsStashMode() {
			target = "merged"
		} else {
			target = "stash"
		}

		if errMsg := state.SwitchMode(target); errMsg != "" {
			state.Message = fmt.Sprintf("Error: %s", errMsg)
			state.MessageIsOK = false
			return nil
		}

		if state.IsStashMode() {
			state.Message = fmt.Sprintf("Switched to stash mode (%d stashes)", state.ItemCount())
		} else {
			state.Message = fmt.Sprintf("Switched to %s branches (%d found)", state.BranchMode, state.ItemCount())
		}
		state.MessageIsOK = true
		return nil
	}
}

func filterOutDeleted(branches []gitpkg.Branch, deleted map[string]bool) []gitpkg.Branch {
	var kept []gitpkg.Branch
	for _, b := range branches {
		key := b.Name
		if b.IsRemote {
			key = b.Remote + "/" + key
		}
		if deleted[key] {
			continue
		}
		b.Selected = false
		kept = append(kept, b)
	}
	return kept
}

func executeStashDrop(state *AppState, g *gui.Gui) error {
	selected := state.SelectedStashes()
	if len(selected) == 0 {
		g.SetCurrentView(viewBranchList)
		return nil
	}

	// Sort by descending index to avoid index shifting issues
	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Index > selected[j].Index
	})

	dropped := 0
	var errors []string
	for _, st := range selected {
		if err := state.GitRunner.DropStash(st.Ref); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", st.Ref, err))
		} else {
			dropped++
		}
	}

	// Re-fetch full stash list (indices shift after drops)
	stashes, _ := state.GitRunner.ListStashes()
	state.Stashes = stashes
	state.AllStashes = stashes
	state.InvalidateModeCache()

	// Fix cursor
	if state.Cursor >= len(state.Stashes) {
		state.Cursor = len(state.Stashes) - 1
	}
	if state.Cursor < 0 {
		state.Cursor = 0
	}
	state.InvalidateFileChangeCache()

	if len(errors) > 0 {
		state.Message = fmt.Sprintf("Dropped %d stashes, %d failed", dropped, len(errors))
		state.MessageIsOK = false
	} else {
		state.Message = fmt.Sprintf("Dropped %d stashes", dropped)
		state.MessageIsOK = true
	}

	g.SetCurrentView(viewBranchList)
	return nil
}
