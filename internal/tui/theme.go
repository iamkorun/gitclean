package tui

import (
	"fmt"
	"os"
	"strings"

	gui "github.com/awesome-gocui/gocui"
)

// Theme holds the color palette for the TUI, inspired by lazygit + Catppuccin/Dracula.
var Theme = struct {
	// Backgrounds
	BgDefault   gui.Attribute
	BgPanel     gui.Attribute
	BgSelection gui.Attribute
	BgOverlay   gui.Attribute

	// Text
	FgDefault gui.Attribute
	FgDim     gui.Attribute
	FgBright  gui.Attribute
	FgTitle   gui.Attribute

	// Semantic colors
	Green   gui.Attribute
	Red     gui.Attribute
	Yellow  gui.Attribute
	Cyan    gui.Attribute
	Magenta gui.Attribute
	Blue    gui.Attribute

	// Borders
	BorderActive   gui.Attribute
	BorderInactive gui.Attribute
}{
	BgDefault:   gui.ColorDefault,
	BgPanel:     gui.ColorDefault,
	BgSelection: gui.NewRGBColor(58, 71, 80),  // #3A4750
	BgOverlay:   gui.NewRGBColor(30, 34, 42),  // #1E222A

	FgDefault: gui.NewRGBColor(200, 210, 220), // #C8D2DC
	FgDim:     gui.NewRGBColor(110, 120, 135), // #6E7887
	FgBright:  gui.NewRGBColor(240, 245, 250), // #F0F5FA
	FgTitle:   gui.NewRGBColor(190, 255, 250), // #BEFFFA

	Green:   gui.NewRGBColor(80, 250, 123),  // #50FA7B (Dracula)
	Red:     gui.NewRGBColor(255, 85, 85),   // #FF5555 (Dracula)
	Yellow:  gui.NewRGBColor(241, 250, 140), // #F1FA8C (Dracula)
	Cyan:    gui.NewRGBColor(139, 233, 253), // #8BE9FD (Dracula)
	Magenta: gui.NewRGBColor(189, 147, 249), // #BD93F9 (Dracula)
	Blue:    gui.NewRGBColor(98, 160, 234),  // #62A0EA

	BorderActive:   gui.NewRGBColor(80, 250, 123), // green = focused
	BorderInactive: gui.NewRGBColor(68, 76, 86),   // #444C56 dim gray
}

// noColor tracks whether color output is disabled.
var noColor bool

// SetNoColor disables color output globally.
func SetNoColor(v bool) {
	noColor = v
}

func init() {
	// Respect NO_COLOR env var (https://no-color.org)
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		noColor = true
	}
}

// DetectColorMode returns the best gocui output mode for the current terminal.
func DetectColorMode() gui.OutputMode {
	if noColor {
		return gui.OutputNormal
	}

	term := os.Getenv("TERM")
	colorTerm := os.Getenv("COLORTERM")

	switch {
	case colorTerm == "truecolor" || colorTerm == "24bit":
		return gui.OutputTrue
	case strings.Contains(term, "256color"):
		return gui.Output256
	default:
		return gui.OutputNormal
	}
}

// StyleView applies the theme to a gocui view.
func StyleView(v *gui.View, title string, active bool) {
	v.Title = " " + title + " "
	v.Wrap = false
	v.Autoscroll = false
	v.Frame = true
	v.FrameRunes = []rune{'─', '│', '╭', '╮', '╰', '╯'}

	if active {
		v.FrameColor = Theme.BorderActive
		v.TitleColor = Theme.Green
	} else {
		v.FrameColor = Theme.BorderInactive
		v.TitleColor = Theme.FgDim
	}

	v.FgColor = Theme.FgDefault
	v.BgColor = Theme.BgDefault
	v.SelFgColor = Theme.FgBright
	v.SelBgColor = Theme.BgSelection
}

// Colored returns text with the given foreground color attribute applied.
// If noColor is set, returns plain text.
func Colored(attr gui.Attribute, text string) string {
	if noColor {
		return text
	}
	// For gocui, we write ANSI escape sequences manually for inline coloring.
	// gocui's view-level colors handle most styling, but for inline mixed colors
	// within a single line we use escape codes.
	r, g, b := rgbFromAttribute(attr)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}

// ColoredBg returns text with foreground and background color.
func ColoredBg(fg, bg gui.Attribute, text string) string {
	if noColor {
		return text
	}
	fr, fg2, fb := rgbFromAttribute(fg)
	br, bg2, bb := rgbFromAttribute(bg)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm%s\x1b[0m", fr, fg2, fb, br, bg2, bb, text)
}

// Bold wraps text in bold ANSI escape.
func Bold(text string) string {
	if noColor {
		return text
	}
	return fmt.Sprintf("\x1b[1m%s\x1b[0m", text)
}

// rgbFromAttribute extracts RGB components from a gocui attribute.
// gocui RGB colors are stored as: (r << 16) | (g << 8) | b + offset
func rgbFromAttribute(attr gui.Attribute) (uint8, uint8, uint8) {
	// gocui.NewRGBColor stores as tcell.NewRGBColor which is just the color value
	// The raw value encoding: Color = (r<<16 | g<<8 | b) + some offset
	// We need to decode it back
	c := int32(attr)
	// gocui uses tcell underneath; the RGB offset is 1 (valid bit)
	// Attributes in gocui: the color portion is in the lower bits
	// For NewRGBColor(r,g,b), the internal value is basically the RGB packed
	// We extract by masking
	if c <= 0 {
		return 200, 210, 220 // default fallback
	}
	// Remove the valid/attribute flags — just keep the color value
	// tcell stores colors as (r<<16|g<<8|b) + ColorValid(1<<24) + ColorIsRGB(1<<25)
	v := c & 0xFFFFFF
	r := uint8((v >> 16) & 0xFF)
	g := uint8((v >> 8) & 0xFF)
	b := uint8(v & 0xFF)
	return r, g, b
}

// PadRight pads a string to width with spaces.
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// RightAlign returns spaces needed to right-align text in a given width.
func RightAlign(text string, width int) string {
	gap := width - len(text)
	if gap <= 0 {
		return text
	}
	return strings.Repeat(" ", gap) + text
}
