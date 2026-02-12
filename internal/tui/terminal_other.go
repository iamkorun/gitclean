//go:build !windows

package tui

// enableWindowsVT100 is a no-op on non-Windows platforms.
func enableWindowsVT100() {}
