package config

// Config represents the merged configuration from global + repo-level files.
type Config struct {
	Protected []string `mapstructure:"protected"`
	Settings  Settings `mapstructure:"settings"`
	Pro       Pro      `mapstructure:"pro"`
}

// Settings contains general behavior configuration.
type Settings struct {
	IncludeRemote bool   `mapstructure:"include_remote"`
	BaseBranch    string `mapstructure:"base_branch"`
	MinAgeDays    int    `mapstructure:"min_age_days"`
	AutoConfirm   bool   `mapstructure:"auto_confirm"`
}

// Pro contains pro-tier feature configuration.
type Pro struct {
	AuditLog      bool     `mapstructure:"audit_log"`
	SlackWebhook  string   `mapstructure:"slack_webhook"`
	MonorepoScope []string `mapstructure:"monorepo_scope"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Protected: []string{"main", "master", "develop"},
		Settings: Settings{
			IncludeRemote: true,
			BaseBranch:    "main",
			MinAgeDays:    7,
			AutoConfirm:   false,
		},
	}
}
