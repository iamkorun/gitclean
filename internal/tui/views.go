package tui

import (
	"fmt"

	gui "github.com/awesome-gocui/gocui"
)

const (
	viewBranchList  = "branchList"
	viewPreview     = "preview"
	viewFileChanges = "fileChanges"
	viewStatusBar   = "statusBar"
	viewHelp        = "helpOverlay"
	viewConfirm     = "confirm"
	viewSearch      = "search"
)

// LayoutManager returns the gocui layout manager function.
func LayoutManager(state *AppState) func(g *gui.Gui) error {
	return func(g *gui.Gui) error {
		maxX, maxY := g.Size()

		// Minimum terminal size check
		if maxX < 90 || maxY < 15 {
			v, err := g.SetView(viewBranchList, 0, 0, maxX-1, maxY-1, 0)
			if err != nil && err != gui.ErrUnknownView {
				return err
			}
			v.Clear()
			fmt.Fprintln(v, "Terminal too small. Resize to at least 90x24.")
			return nil
		}

		// 3-panel split: 35% branch list | 25% preview | 40% file changes
		split1 := maxX * 35 / 100 // branch list ends
		split2 := maxX * 60 / 100 // preview ends, file changes starts
		statusH := 5 // status bar height
		if state.HasActiveFilter() {
			statusH = 6
		}
		searchH := 0               // search bar height

		// Search bar (above branch list)
		if state.SearchMode {
			searchH = 2
			if v, err := g.SetView(viewSearch, 0, 0, split1-1, searchH, 0); err != nil {
				if err != gui.ErrUnknownView {
					return err
				}
				v.Frame = true
				v.FrameRunes = []rune{'─', '│', '╭', '╮', '╰', '╯'}
				v.Editable = false
			}
			sv, _ := g.View(viewSearch)
			if sv != nil {
				sv.Clear()
				sv.FrameColor = Theme.Yellow
				sv.TitleColor = Theme.Yellow
				sv.Title = " Search "
				sv.FgColor = Theme.FgDefault
				prompt := Colored(Theme.Yellow, "/") + Colored(Theme.FgBright, state.SearchQuery) + Colored(Theme.FgDim, "_")
				var matchCount, totalCount int
				if state.IsStashMode() {
					matchCount = len(state.Stashes)
					totalCount = len(state.AllStashes)
				} else {
					matchCount = len(state.Branches)
					totalCount = len(state.AllBranches)
				}
				info := Colored(Theme.FgDim, fmt.Sprintf("  %d/%d", matchCount, totalCount))
				fmt.Fprintf(sv, " %s%s", prompt, info)
			}
		} else {
			g.DeleteView(viewSearch)
		}

		// Mode-aware branch list title
		var branchTitle string
		if state.IsStashMode() {
			branchTitle = fmt.Sprintf("Stashes [%d/%d]", state.Cursor+1, len(state.Stashes))
			if len(state.Stashes) == 0 {
				branchTitle = "Stashes [0]"
			}
		} else {
			modeLabel := "Merged"
			if state.BranchMode == "unmerged" {
				modeLabel = "Unmerged"
			}
			branchTitle = fmt.Sprintf("%s Branches [%d/%d]", modeLabel, state.Cursor+1, len(state.Branches))
		}
		if state.HasActiveFilter() {
			branchTitle += fmt.Sprintf(" ~ /%s/", state.SearchQuery)
		}

		// Branch list (left panel — 35%)
		if v, err := g.SetView(viewBranchList, 0, searchH, split1-1, maxY-statusH-1, 0); err != nil {
			if err != gui.ErrUnknownView {
				return err
			}
			v.Highlight = false
			StyleView(v, branchTitle, state.ActivePanel == viewBranchList)
		} else {
			StyleView(v, branchTitle, state.ActivePanel == viewBranchList)
		}

		// Preview (middle panel — 25%)
		previewTitle := "Branch Detail"
		if state.IsStashMode() {
			previewTitle = "Stash Detail"
		}
		if v, err := g.SetView(viewPreview, split1, 0, split2-1, maxY-statusH-1, 0); err != nil {
			if err != gui.ErrUnknownView {
				return err
			}
			StyleView(v, previewTitle, state.ActivePanel == viewPreview)
		} else {
			StyleView(v, previewTitle, state.ActivePanel == viewPreview)
		}

		// File changes (right panel — 40%)
		if v, err := g.SetView(viewFileChanges, split2, 0, maxX-1, maxY-statusH-1, 0); err != nil {
			if err != gui.ErrUnknownView {
				return err
			}
			StyleView(v, "File Changes", state.ActivePanel == viewFileChanges)
		} else {
			StyleView(v, "File Changes", state.ActivePanel == viewFileChanges)
		}

		// Status bar (bottom)
		if v, err := g.SetView(viewStatusBar, 0, maxY-statusH, maxX-1, maxY-1, 0); err != nil {
			if err != gui.ErrUnknownView {
				return err
			}
			StyleView(v, "Status", false)
		}

		// Render content into views
		if v, err := g.View(viewBranchList); err == nil {
			RenderBranchList(v, state)
		}
		if v, err := g.View(viewPreview); err == nil {
			RenderPreview(v, state)
		}
		if v, err := g.View(viewFileChanges); err == nil {
			_, h := v.Size()
			state.FileViewHeight = h
			if state.NeedsFileChangeLoad() {
				state.LoadFileChanges()
			}
			RenderFileChanges(v, state)
		}
		if v, err := g.View(viewStatusBar); err == nil {
			RenderStatusBar(v, state)
		}

		// Set focus based on active panel
		if state.SearchMode {
			g.SetCurrentView(viewSearch)
		} else if !state.ShowHelp && !state.ShowConfirm {
			g.SetCurrentView(state.ActivePanel)
		}

		// Help overlay
		if state.ShowHelp {
			renderHelpOverlay(g, maxX, maxY)
		} else {
			g.DeleteView(viewHelp)
		}

		// Confirm dialog
		if state.ShowConfirm {
			renderConfirmDialog(g, state, maxX, maxY)
		} else {
			g.DeleteView(viewConfirm)
		}

		return nil
	}
}

func renderHelpOverlay(g *gui.Gui, maxX, maxY int) {
	w, h := 50, 21
	x0, y0 := (maxX-w)/2, (maxY-h)/2

	v, err := g.SetView(viewHelp, x0, y0, x0+w, y0+h, 0)
	if err != nil && err != gui.ErrUnknownView {
		return
	}

	v.Clear()
	StyleView(v, "Help", true)
	v.TitleColor = Theme.Cyan

	helpLines := []struct{ key, desc string }{
		{"↑ / k", "Move cursor up"},
		{"↓ / j", "Move cursor down"},
		{"PgUp/PgDn", "Page up / down"},
		{"g / Home", "Jump to top"},
		{"G / End", "Jump to bottom"},
		{"Space", "Toggle selection"},
		{"a", "Select all branches"},
		{"n", "Deselect all branches"},
		{"/", "Search / filter branches"},
		{"Esc", "Clear active filter"},
		{"m", "Toggle merged/unmerged"},
		{"s", "Toggle stash mode"},
		{"Tab", "Switch panel focus"},
		{"d", "Toggle dry-run preview"},
		{"Enter", "Delete selected branches"},
		{"u", "Undo last deletion"},
		{"?", "Toggle this help"},
		{"q / Ctrl+C", "Quit"},
	}

	fmt.Fprintln(v, "")
	for _, l := range helpLines {
		fmt.Fprintf(v, "  %s  %s\n",
			Colored(Theme.Blue, PadRight(l.key, 14)),
			Colored(Theme.FgDefault, l.desc))
	}

	g.SetCurrentView(viewHelp)
}

func renderConfirmDialog(g *gui.Gui, state *AppState, maxX, maxY int) {
	if state.IsStashMode() {
		renderStashConfirmDialog(g, state, maxX, maxY)
		return
	}

	selected := state.SelectedBranches()
	count := len(selected)

	// Size dialog to fit branch list (max 10 shown) + header/footer
	listMax := count
	if listMax > 10 {
		listMax = 10
	}
	h := listMax + 8 // header(3) + list + footer(2) + frame(2) + padding
	if h > maxY-4 {
		h = maxY - 4
	}
	w := 56
	if w > maxX-4 {
		w = maxX - 4
	}
	x0, y0 := (maxX-w)/2, (maxY-h)/2

	v, err := g.SetView(viewConfirm, x0, y0, x0+w, y0+h, 0)
	if err != nil && err != gui.ErrUnknownView {
		return
	}

	v.Clear()
	v.Title = " Confirm Deletion "
	v.Frame = true
	v.FrameRunes = []rune{'─', '│', '╭', '╮', '╰', '╯'}
	v.FrameColor = Theme.Red
	v.TitleColor = Theme.Red
	v.FgColor = Theme.FgDefault
	v.BgColor = Theme.BgDefault

	fmt.Fprintln(v, "")
	fmt.Fprintf(v, "  Delete %s branches?\n",
		Colored(Theme.Red, fmt.Sprintf("%d", count)))
	fmt.Fprintln(v, "")

	// List branches to be deleted
	for i, b := range selected {
		if i >= 10 {
			fmt.Fprintf(v, "  %s\n",
				Colored(Theme.FgDim, fmt.Sprintf("  ... and %d more", count-10)))
			break
		}
		name := b.Name
		if b.IsRemote {
			name = b.Remote + "/" + b.Name + Colored(Theme.FgDim, " (remote)")
		}
		fmt.Fprintf(v, "    %s %s\n",
			Colored(Theme.Red, "-"),
			Colored(Theme.Cyan, name))
	}

	fmt.Fprintln(v, "")
	fmt.Fprintf(v, "  %s confirm    %s cancel\n",
		Colored(Theme.Green, "[Enter/y]"),
		Colored(Theme.Blue, "[Esc/n]"))

	g.SetCurrentView(viewConfirm)
}

func renderStashConfirmDialog(g *gui.Gui, state *AppState, maxX, maxY int) {
	selected := state.SelectedStashes()
	count := len(selected)

	listMax := count
	if listMax > 10 {
		listMax = 10
	}
	h := listMax + 8
	if h > maxY-4 {
		h = maxY - 4
	}
	w := 56
	if w > maxX-4 {
		w = maxX - 4
	}
	x0, y0 := (maxX-w)/2, (maxY-h)/2

	v, err := g.SetView(viewConfirm, x0, y0, x0+w, y0+h, 0)
	if err != nil && err != gui.ErrUnknownView {
		return
	}

	v.Clear()
	v.Title = " Confirm Drop "
	v.Frame = true
	v.FrameRunes = []rune{'─', '│', '╭', '╮', '╰', '╯'}
	v.FrameColor = Theme.Yellow
	v.TitleColor = Theme.Yellow
	v.FgColor = Theme.FgDefault
	v.BgColor = Theme.BgDefault

	fmt.Fprintln(v, "")
	fmt.Fprintf(v, "  Drop %s stashes?\n",
		Colored(Theme.Yellow, fmt.Sprintf("%d", count)))
	fmt.Fprintln(v, "")

	for i, st := range selected {
		if i >= 10 {
			fmt.Fprintf(v, "  %s\n",
				Colored(Theme.FgDim, fmt.Sprintf("  ... and %d more", count-10)))
			break
		}
		fmt.Fprintf(v, "    %s %s %s\n",
			Colored(Theme.Yellow, "-"),
			Colored(Theme.Magenta, st.Ref),
			Colored(Theme.FgDim, st.Message))
	}

	fmt.Fprintln(v, "")
	fmt.Fprintf(v, "  %s confirm    %s cancel\n",
		Colored(Theme.Green, "[Enter/y]"),
		Colored(Theme.Blue, "[Esc/n]"))

	g.SetCurrentView(viewConfirm)
}
