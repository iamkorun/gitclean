package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// ConfigDir returns the gitclean config directory per OS:
//
//	Windows:  %APPDATA%\gitclean\
//	macOS:    ~/Library/Application Support/gitclean/
//	Linux:    $XDG_CONFIG_HOME/gitclean/ (fallback: ~/.config/gitclean/)
func ConfigDir() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "gitclean")
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "gitclean")
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, "gitclean")
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".config", "gitclean")
	}
}

// HistoryFile returns the path to the deletion history file.
func HistoryFile() string {
	return filepath.Join(ConfigDir(), "history.json")
}

// LicenseCacheFile returns the path to the cached license file.
func LicenseCacheFile() string {
	return filepath.Join(ConfigDir(), "license.json")
}

// GlobalConfigFile returns the path to the global config file.
func GlobalConfigFile() string {
	return filepath.Join(ConfigDir(), "config.yml")
}

// EnsureConfigDir creates the config directory if it doesn't exist.
func EnsureConfigDir() error {
	return os.MkdirAll(ConfigDir(), 0755)
}
