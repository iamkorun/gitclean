package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Load reads and merges configuration from global + repo-level files.
// Priority: repo-level .gitclean.yml > global config > defaults.
func Load(repoDir string) (Config, error) {
	cfg := DefaultConfig()

	// Load global config if it exists
	globalFile := GlobalConfigFile()
	if _, err := os.Stat(globalFile); err == nil {
		if err := loadFile(globalFile, &cfg); err != nil {
			return cfg, fmt.Errorf("loading global config: %w", err)
		}
	}

	// Load repo-level config (overrides global)
	repoFile := filepath.Join(repoDir, ".gitclean.yml")
	if _, err := os.Stat(repoFile); err == nil {
		if err := loadFile(repoFile, &cfg); err != nil {
			return cfg, fmt.Errorf("loading repo config: %w", err)
		}
	}

	return cfg, nil
}

func loadFile(path string, cfg *Config) error {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	if err := v.Unmarshal(cfg); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	return nil
}

// InitRepoConfig creates a default .gitclean.yml in the repo root if one doesn't exist.
// Returns true if a new file was created.
func InitRepoConfig(repoDir string) (bool, error) {
	repoFile := filepath.Join(repoDir, ".gitclean.yml")
	if _, err := os.Stat(repoFile); err == nil {
		return false, nil // already exists
	}

	content := `# .gitclean.yml — repo-level config
protected:
  - main
  - master
  - develop
  - "release/*"
  - "hotfix/*"

settings:
  include_remote: true
  base_branch: main
  min_age_days: 0
  auto_confirm: false
`
	if err := os.WriteFile(repoFile, []byte(content), 0644); err != nil {
		return false, fmt.Errorf("creating %s: %w", repoFile, err)
	}
	return true, nil
}

// Show returns the current configuration as a formatted string.
func Show(repoDir string) (string, error) {
	cfg, err := Load(repoDir)
	if err != nil {
		return "", err
	}

	out := "Protected branches:\n"
	for _, p := range cfg.Protected {
		out += fmt.Sprintf("  - %s\n", p)
	}
	out += fmt.Sprintf("\nSettings:\n")
	out += fmt.Sprintf("  base_branch:    %s\n", cfg.Settings.BaseBranch)
	out += fmt.Sprintf("  include_remote: %v\n", cfg.Settings.IncludeRemote)
	out += fmt.Sprintf("  min_age_days:   %d\n", cfg.Settings.MinAgeDays)
	out += fmt.Sprintf("  auto_confirm:   %v\n", cfg.Settings.AutoConfirm)

	out += fmt.Sprintf("\nConfig locations:\n")
	out += fmt.Sprintf("  global: %s\n", GlobalConfigFile())
	repoFile := filepath.Join(repoDir, ".gitclean.yml")
	if _, err := os.Stat(repoFile); err == nil {
		out += fmt.Sprintf("  repo:   %s\n", repoFile)
	} else {
		out += fmt.Sprintf("  repo:   (none)\n")
	}

	return out, nil
}
