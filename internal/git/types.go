package git

import "time"

// Branch holds metadata about a git branch.
type Branch struct {
	Name          string
	IsRemote      bool
	Remote        string // e.g. "origin"
	MergedAt      time.Time
	Author        string
	LastCommitMsg string
	ShortSHA      string
	Selected      bool
}

// FileChange represents a single file changed between two branches.
type FileChange struct {
	Status     string // "A", "M", "D", "R"
	Path       string
	OldPath    string // only for renames
	Insertions int
	Deletions  int
}

// Stash holds metadata about a git stash entry.
type Stash struct {
	Index    int       // 0, 1, 2...
	Ref      string    // "stash@{0}"
	Message  string    // stash message
	Branch   string    // branch stash was created on
	Date     time.Time
	ShortSHA string
	Selected bool
}

// CreatedAgo returns a human-readable relative time since stash creation.
func (s Stash) CreatedAgo() string {
	return relativeTime(s.Date)
}

// MergedAgo returns a human-readable relative time since merge.
func (b Branch) MergedAgo() string {
	return relativeTime(b.MergedAt)
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		return pluralize(m, "min") + " ago"
	case d < 24*time.Hour:
		h := int(d.Hours())
		return pluralize(h, "hour") + " ago"
	case d < 7*24*time.Hour:
		days := int(d.Hours() / 24)
		return pluralize(days, "day") + " ago"
	case d < 30*24*time.Hour:
		weeks := int(d.Hours() / 24 / 7)
		return pluralize(weeks, "week") + " ago"
	case d < 365*24*time.Hour:
		months := int(d.Hours() / 24 / 30)
		return pluralize(months, "month") + " ago"
	default:
		years := int(d.Hours() / 24 / 365)
		return pluralize(years, "year") + " ago"
	}
}

// DaysSinceMerge returns the number of days since the branch was merged.
func (b Branch) DaysSinceMerge() int {
	return int(time.Since(b.MergedAt).Hours() / 24)
}

// DisplayName returns the branch name without the remote prefix for remote branches.
func (b Branch) DisplayName() string {
	return b.Name
}

func pluralize(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return itoa(n) + " " + unit + "s"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
