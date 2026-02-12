package tui

import (
	"fmt"
	"strings"

	gui "github.com/awesome-gocui/gocui"
	gitpkg "github.com/iamkorun/gitclean/internal/git"
)

// RenderPreview writes the branch detail content into the preview view.
func RenderPreview(v *gui.View, state *AppState) {
	v.Clear()

	if state.IsStashMode() {
		renderStashPreview(v, state)
		return
	}

	b := state.CurrentBranch()
	if b == nil {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, Colored(Theme.FgDim, "  No branch selected"))
		return
	}

	fmt.Fprintln(v, renderPreviewContent(*b, state.BranchMode))
}

func renderStashPreview(v *gui.View, state *AppState) {
	st := state.CurrentStash()
	if st == nil {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, Colored(Theme.FgDim, "  No stash selected"))
		return
	}

	var buf strings.Builder
	buf.WriteString("\n")

	type row struct {
		label      string
		value      string
		valueColor gui.Attribute
	}

	branch := st.Branch
	if branch == "" {
		branch = "(unknown)"
	}

	rows := []row{
		{"Ref", st.Ref, Theme.Magenta},
		{"Created", st.CreatedAgo(), Theme.FgDefault},
		{"Branch", branch, Theme.Cyan},
		{"Commit", st.ShortSHA, Theme.Yellow},
		{"Message", st.Message, Theme.FgDefault},
	}

	for _, r := range rows {
		label := Colored(Theme.FgDim, PadRight(r.label, 10))
		value := Colored(r.valueColor, r.value)
		buf.WriteString(fmt.Sprintf("  %s %s\n", label, value))
	}

	fmt.Fprintln(v, buf.String())
}

func renderPreviewContent(b gitpkg.Branch, mode string) string {
	var buf strings.Builder

	buf.WriteString("\n")

	// Metadata rows: label + value
	type row struct {
		label      string
		value      string
		valueColor gui.Attribute
	}

	remote := "(local)"
	if b.IsRemote {
		remote = b.Remote
	}

	timeLabel := "Merged"
	if mode == "unmerged" {
		timeLabel = "Last Commit"
	}

	rows := []row{
		{"Name", b.Name, Theme.Cyan},
		{timeLabel, b.MergedAgo(), Theme.FgDefault},
		{"Author", b.Author, Theme.FgDefault},
		{"Commit", b.ShortSHA, Theme.Yellow},
		{"Message", b.LastCommitMsg, Theme.FgDefault},
		{"Remote", remote, Theme.FgDefault},
	}

	for _, r := range rows {
		label := Colored(Theme.FgDim, PadRight(r.label, 10))
		value := Colored(r.valueColor, r.value)
		buf.WriteString(fmt.Sprintf("  %s %s\n", label, value))
	}

	// Status indicator
	buf.WriteString("\n")
	var status string
	if mode == "unmerged" {
		status = Colored(Theme.Red, "● not merged")
	} else if b.DaysSinceMerge() < 3 {
		status = Colored(Theme.Yellow, "● merged recently")
	} else {
		status = Colored(Theme.Green, "● merged & safe")
	}
	buf.WriteString(fmt.Sprintf("  %s  %s\n", Colored(Theme.FgDim, PadRight("Status", 10)), status))

	return buf.String()
}
