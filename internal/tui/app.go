package tui

import (
	"fmt"
	"runtime"

	gui "github.com/awesome-gocui/gocui"
	"github.com/iamkorun/gitclean/internal/config"
	gitpkg "github.com/iamkorun/gitclean/internal/git"
)

// Run initializes and starts the TUI application.
func Run(branches []gitpkg.Branch, cfg config.Config, runner *gitpkg.Runner, baseBranch string) error {
	if runtime.GOOS == "windows" {
		enableWindowsVT100()
	}

	mode := DetectColorMode()
	g, err := gui.NewGui(mode, true)
	if err != nil {
		// Fallback to basic output
		g, err = gui.NewGui(gui.OutputNormal, true)
		if err != nil {
			return fmt.Errorf("creating TUI: %w", err)
		}
	}
	defer g.Close()

	g.Highlight = true
	g.SelFgColor = Theme.FgBright
	g.SelBgColor = Theme.BgSelection
	g.SelFrameColor = Theme.BorderActive
	g.FgColor = Theme.FgDefault
	g.BgColor = gui.ColorDefault
	g.SupportOverlaps = true
	g.Mouse = true

	state := NewAppState(branches, cfg, runner, baseBranch)

	g.SetManagerFunc(LayoutManager(state))

	if err := SetKeybindings(g, state); err != nil {
		return fmt.Errorf("setting keybindings: %w", err)
	}

	if err := g.MainLoop(); err != nil && err != gui.ErrQuit {
		return fmt.Errorf("TUI error: %w", err)
	}

	return nil
}
