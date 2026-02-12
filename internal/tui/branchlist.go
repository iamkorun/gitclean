package tui

import (
	"fmt"
	"strings"

	gui "github.com/awesome-gocui/gocui"
	gitpkg "github.com/iamkorun/gitclean/internal/git"
)

// RenderBranchList writes the branch list content into the view.
func RenderBranchList(v *gui.View, state *AppState) {
	v.Clear()

	if state.IsStashMode() {
		renderStashList(v, state)
		return
	}

	if len(state.Branches) == 0 {
		fmt.Fprintln(v, "")
		if state.BranchMode == "unmerged" {
			fmt.Fprintln(v, Colored(Theme.FgDim, "  No unmerged branches found."))
		} else {
			fmt.Fprintln(v, Colored(Theme.FgDim, "  No merged branches found."))
			fmt.Fprintln(v, Colored(Theme.FgDim, "  All clean!"))
		}
		return
	}

	width, height := v.Size()

	// Update view height for scroll calculations
	state.ViewHeight = height
	state.fixScroll()

	// Render only visible window
	end := state.ScrollOffset + height
	if end > len(state.Branches) {
		end = len(state.Branches)
	}

	for i := state.ScrollOffset; i < end; i++ {
		highlighted := i == state.Cursor
		line := renderBranchLine(state.Branches[i], width, highlighted)
		fmt.Fprintln(v, line)
	}
}

func renderStashList(v *gui.View, state *AppState) {
	if len(state.Stashes) == 0 {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, Colored(Theme.FgDim, "  No stashes found."))
		return
	}

	width, height := v.Size()
	state.ViewHeight = height
	state.fixScroll()

	end := state.ScrollOffset + height
	if end > len(state.Stashes) {
		end = len(state.Stashes)
	}

	for i := state.ScrollOffset; i < end; i++ {
		highlighted := i == state.Cursor
		line := renderStashLine(state.Stashes[i], width, highlighted)
		fmt.Fprintln(v, line)
	}
}

func renderStashLine(s gitpkg.Stash, width int, highlighted bool) string {
	cursor := "  "
	if highlighted {
		cursor = Colored(Theme.Green, "> ")
	}

	checkbox := Colored(Theme.FgDim, "[ ]")
	if s.Selected {
		checkbox = Colored(Theme.Green, "[x]")
	}

	// Stash index badge: {0}, {1}, etc.
	indexStr := fmt.Sprintf("{%d}", s.Index)

	age := s.CreatedAgo()

	// Layout: "> [x] {0} stash message        3d ago"
	// Reserve: cursor(2) + checkbox(4) + space(1) + index + space(1) + age + padding(4)
	nameWidth := width - 2 - 4 - 1 - len(indexStr) - 1 - len(age) - 4
	if nameWidth < 10 {
		nameWidth = 10
	}

	displayMsg := s.Message
	if len(displayMsg) > nameWidth {
		displayMsg = displayMsg[:nameWidth-1] + "…"
	}

	var indexPart, msgPart, agePart string
	switch {
	case highlighted && s.Selected:
		indexPart = Colored(Theme.Magenta, indexStr)
		msgPart = Colored(Theme.Green, PadRight(displayMsg, nameWidth))
		agePart = Colored(Theme.FgBright, age)
	case highlighted:
		indexPart = Colored(Theme.Magenta, indexStr)
		msgPart = Colored(Theme.FgBright, PadRight(displayMsg, nameWidth))
		agePart = Colored(Theme.FgDefault, age)
	case s.Selected:
		indexPart = Colored(Theme.Magenta, indexStr)
		msgPart = Colored(Theme.Green, PadRight(displayMsg, nameWidth))
		agePart = Colored(Theme.FgDefault, age)
	default:
		indexPart = Colored(Theme.Magenta, indexStr)
		msgPart = Colored(Theme.Cyan, PadRight(displayMsg, nameWidth))
		agePart = Colored(Theme.FgDim, age)
	}

	line := fmt.Sprintf("%s%s %s %s  %s", cursor, checkbox, indexPart, msgPart, agePart)

	remaining := width - visualLen(line)
	if remaining > 0 {
		line += strings.Repeat(" ", remaining)
	}

	return line
}

func renderBranchLine(b gitpkg.Branch, width int, highlighted bool) string {
	// Cursor indicator
	cursor := "  "
	if highlighted {
		cursor = Colored(Theme.Green, "> ")
	}

	// Checkbox: [x] selected, [ ] unselected
	checkbox := Colored(Theme.FgDim, "[ ]")
	if b.Selected {
		checkbox = Colored(Theme.Green, "[x]")
	}

	// Branch name
	name := b.Name
	if b.IsRemote {
		name = b.Remote + "/" + b.Name
	}

	// Age
	age := b.MergedAgo()

	// Layout: "> [x] branch-name        3w ago  R"
	// Reserve: cursor(2) + checkbox(4) + space(1) + age + padding(4)
	nameWidth := width - 2 - 4 - 1 - len(age) - 4
	if nameWidth < 10 {
		nameWidth = 10
	}

	// Truncate branch name if too long
	displayName := name
	if len(displayName) > nameWidth {
		displayName = displayName[:nameWidth-1] + "…"
	}

	// Apply colors based on state
	var namePart, agePart string
	switch {
	case highlighted && b.Selected:
		namePart = Colored(Theme.Green, PadRight(displayName, nameWidth))
		agePart = Colored(Theme.FgBright, age)
	case highlighted:
		namePart = Colored(Theme.FgBright, PadRight(displayName, nameWidth))
		agePart = Colored(Theme.FgDefault, age)
	case b.Selected:
		namePart = Colored(Theme.Green, PadRight(displayName, nameWidth))
		agePart = Colored(Theme.FgDefault, age)
	default:
		namePart = Colored(Theme.Cyan, PadRight(displayName, nameWidth))
		agePart = Colored(Theme.FgDim, age)
	}

	// Remote indicator
	remoteBadge := ""
	if b.IsRemote {
		remoteBadge = Colored(Theme.FgDim, " R")
	}

	// Build final line
	line := fmt.Sprintf("%s%s %s  %s%s", cursor, checkbox, namePart, agePart, remoteBadge)

	// Pad remaining space
	remaining := width - visualLen(line)
	if remaining > 0 {
		line += strings.Repeat(" ", remaining)
	}

	return line
}

// visualLen estimates the visible length of a string, stripping ANSI escapes.
func visualLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		n++
	}
	return n
}
