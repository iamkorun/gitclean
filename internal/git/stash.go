package git

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ListStashes returns all stash entries in the repository.
func (r *Runner) ListStashes() ([]Stash, error) {
	out, err := r.run("stash", "list", "--format=%H%n%gd%n%gs%n%ai")
	if err != nil {
		// No stashes is not an error
		if strings.Contains(err.Error(), "exit status") {
			return nil, nil
		}
		return nil, fmt.Errorf("listing stashes: %w", err)
	}

	if strings.TrimSpace(out) == "" {
		return nil, nil
	}

	lines := strings.Split(out, "\n")
	var stashes []Stash
	idx := 0

	for i := 0; i+3 < len(lines); i += 4 {
		sha := strings.TrimSpace(lines[i])
		ref := strings.TrimSpace(lines[i+1])
		msg := strings.TrimSpace(lines[i+2])
		dateStr := strings.TrimSpace(lines[i+3])

		date, err := time.Parse("2006-01-02 15:04:05 -0700", dateStr)
		if err != nil {
			date = time.Now()
		}

		shortSHA := sha
		if len(sha) > 7 {
			shortSHA = sha[:7]
		}

		branch := extractStashBranch(msg)

		stashes = append(stashes, Stash{
			Index:    idx,
			Ref:      ref,
			Message:  msg,
			Branch:   branch,
			Date:     date,
			ShortSHA: shortSHA,
		})
		idx++
	}

	return stashes, nil
}

// DropStash drops a single stash entry by ref (e.g. "stash@{0}").
func (r *Runner) DropStash(ref string) error {
	_, err := r.run("stash", "drop", ref)
	if err != nil {
		return fmt.Errorf("dropping stash %q: %w", ref, err)
	}
	return nil
}

// StashShow returns the list of changed files in a stash entry.
func (r *Runner) StashShow(ref string) ([]FileChange, error) {
	nameStatusOut, err := r.run("stash", "show", "--name-status", ref)
	if err != nil {
		return nil, fmt.Errorf("stash show name-status: %w", err)
	}

	numstatOut, err := r.run("stash", "show", "--numstat", ref)
	if err != nil {
		return nil, fmt.Errorf("stash show numstat: %w", err)
	}

	var changes []FileChange
	for _, line := range strings.Split(nameStatusOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		status := parts[0]
		fc := FileChange{Path: parts[1]}

		if strings.HasPrefix(status, "R") {
			fc.Status = "R"
			if len(parts) >= 3 {
				fc.OldPath = parts[1]
				fc.Path = parts[2]
			}
		} else {
			fc.Status = status[:1]
		}
		changes = append(changes, fc)
	}

	numstatMap := make(map[string][2]int)
	for _, line := range strings.Split(numstatOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		ins, _ := strconv.Atoi(parts[0])
		del, _ := strconv.Atoi(parts[1])
		path := parts[2]
		if idx := strings.Index(path, " => "); idx >= 0 {
			newPath := strings.TrimSpace(path[idx+4:])
			if braceStart := strings.Index(path, "{"); braceStart >= 0 {
				prefix := path[:braceStart]
				if braceEnd := strings.Index(newPath, "}"); braceEnd >= 0 {
					newPath = prefix + newPath[:braceEnd]
				}
			}
			numstatMap[newPath] = [2]int{ins, del}
		} else {
			numstatMap[path] = [2]int{ins, del}
		}
	}

	for i := range changes {
		if stats, ok := numstatMap[changes[i].Path]; ok {
			changes[i].Insertions = stats[0]
			changes[i].Deletions = stats[1]
		}
	}

	return changes, nil
}

// extractStashBranch extracts the branch name from a stash message.
// Messages typically look like "WIP on main: abc1234 commit msg" or "On main: commit msg".
func extractStashBranch(msg string) string {
	for _, prefix := range []string{"WIP on ", "On ", "index on "} {
		if strings.HasPrefix(msg, prefix) {
			rest := msg[len(prefix):]
			if idx := strings.Index(rest, ":"); idx >= 0 {
				return rest[:idx]
			}
		}
	}
	return ""
}
