package license

import (
	"encoding/json"
	"os"
	"time"

	"github.com/iamkorun/gitclean/internal/config"
)

// CachedLicense stores the license check result locally.
type CachedLicense struct {
	IsPro     bool      `json:"is_pro"`
	ExpiresAt time.Time `json:"expires_at"`
	CheckedAt time.Time `json:"checked_at"`
}

// IsPro checks if the user has a valid Pro license.
// Reads from local cache first; if cache is expired or missing, defaults to free tier.
// Network calls to keygen.sh are intentionally not implemented yet — this is a stub
// that will be connected when the licensing infrastructure is ready.
func IsPro() bool {
	cached := loadCache()
	if cached != nil && time.Now().Before(cached.ExpiresAt) {
		return cached.IsPro
	}

	// TODO: call keygen.sh API when licensing is set up
	// For now, default to free tier (never block the user)
	return false
}

// RequiresPro checks if a feature name requires a Pro license.
func RequiresPro(feature string) bool {
	proFeatures := map[string]bool{
		"monorepo":     true,
		"audit_log":    true,
		"slack_notify": true,
		"team_config":  true,
	}
	return proFeatures[feature]
}

func loadCache() *CachedLicense {
	data, err := os.ReadFile(config.LicenseCacheFile())
	if err != nil {
		return nil
	}
	var c CachedLicense
	if err := json.Unmarshal(data, &c); err != nil {
		return nil
	}
	return &c
}
