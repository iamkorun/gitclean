package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Runner executes git commands against a repository.
type Runner struct {
	gitBin  string
	repoDir string
}

// NewRunner creates a Runner, locating the git binary and repo root.
func NewRunner() (*Runner, error) {
	bin, err := FindGitBinary()
	if err != nil {
		return nil, err
	}

	out, err := runGit(bin, "", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}
	repoDir := strings.TrimSpace(out)

	return &Runner{gitBin: bin, repoDir: repoDir}, nil
}

// RepoDir returns the repository root directory.
func (r *Runner) RepoDir() string {
	return r.repoDir
}

// CurrentBranch returns the name of the currently checked-out branch.
func (r *Runner) CurrentBranch() (string, error) {
	out, err := r.run("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("getting current branch: %w", err)
	}
	return strings.TrimSpace(out), nil
}

// ListMergedBranches returns local branches that have been merged into baseBranch,
// excluding the baseBranch itself and any protected branches.
func (r *Runner) ListMergedBranches(baseBranch string, protected []string) ([]Branch, error) {
	out, err := r.run("branch", "--merged", baseBranch)
	if err != nil {
		return nil, fmt.Errorf("listing merged branches: %w", err)
	}

	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		name = strings.TrimPrefix(name, "* ")
		if name == "" || name == baseBranch {
			continue
		}
		if isProtected(name, protected) {
			continue
		}

		b, err := r.branchInfo(name, false, "")
		if err != nil {
			continue // skip branches we can't inspect
		}
		branches = append(branches, b)
	}

	return branches, nil
}

// ListUnmergedBranches returns local branches that have NOT been merged into baseBranch.
func (r *Runner) ListUnmergedBranches(baseBranch string, protected []string) ([]Branch, error) {
	out, err := r.run("branch", "--no-merged", baseBranch)
	if err != nil {
		return nil, fmt.Errorf("listing unmerged branches: %w", err)
	}

	current, _ := r.CurrentBranch()

	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		name = strings.TrimPrefix(name, "* ")
		if name == "" || name == baseBranch || name == current {
			continue
		}
		if isProtected(name, protected) {
			continue
		}

		b, err := r.branchInfo(name, false, "")
		if err != nil {
			continue
		}
		branches = append(branches, b)
	}

	return branches, nil
}

// ListRemoteUnmergedBranches returns remote branches NOT merged into baseBranch.
func (r *Runner) ListRemoteUnmergedBranches(baseBranch string, protected []string) ([]Branch, error) {
	out, err := r.run("branch", "-r", "--no-merged", baseBranch)
	if err != nil {
		return nil, fmt.Errorf("listing remote unmerged branches: %w", err)
	}

	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name == "" || strings.Contains(name, "->") {
			continue
		}

		parts := strings.SplitN(name, "/", 2)
		if len(parts) != 2 {
			continue
		}
		remote := parts[0]
		branchName := parts[1]

		if branchName == baseBranch {
			continue
		}
		if isProtected(branchName, protected) {
			continue
		}

		b, err := r.branchInfo(name, true, remote)
		if err != nil {
			continue
		}
		b.Name = branchName
		branches = append(branches, b)
	}

	return branches, nil
}

// ListRemoteMergedBranches returns remote branches merged into baseBranch.
func (r *Runner) ListRemoteMergedBranches(baseBranch string, protected []string) ([]Branch, error) {
	out, err := r.run("branch", "-r", "--merged", baseBranch)
	if err != nil {
		return nil, fmt.Errorf("listing remote merged branches: %w", err)
	}

	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name == "" || strings.Contains(name, "->") {
			continue // skip HEAD pointers like origin/HEAD -> origin/main
		}

		// Parse remote/branch format
		parts := strings.SplitN(name, "/", 2)
		if len(parts) != 2 {
			continue
		}
		remote := parts[0]
		branchName := parts[1]

		if branchName == baseBranch {
			continue
		}
		if isProtected(branchName, protected) {
			continue
		}

		b, err := r.branchInfo(name, true, remote)
		if err != nil {
			continue
		}
		b.Name = branchName
		branches = append(branches, b)
	}

	return branches, nil
}

// DeleteLocalBranch deletes a local branch.
func (r *Runner) DeleteLocalBranch(name string) error {
	_, err := r.run("branch", "-d", name)
	if err != nil {
		return fmt.Errorf("deleting local branch %q: %w", name, err)
	}
	return nil
}

// ForceDeleteLocalBranch force-deletes a local branch (even if not merged).
func (r *Runner) ForceDeleteLocalBranch(name string) error {
	_, err := r.run("branch", "-D", name)
	if err != nil {
		return fmt.Errorf("force-deleting local branch %q: %w", name, err)
	}
	return nil
}

// DiffFileStats returns the list of changed files between baseBranch and branch,
// with status (A/M/D/R) and insertion/deletion counts.
func (r *Runner) DiffFileStats(baseBranch, branch string) ([]FileChange, error) {
	// Find merge base
	mergeBaseOut, err := r.run("merge-base", baseBranch, branch)
	if err != nil {
		return nil, fmt.Errorf("finding merge-base: %w", err)
	}
	mergeBase := strings.TrimSpace(mergeBaseOut)

	// Get name-status (A/M/D/R + paths)
	nameStatusOut, err := r.run("diff", "--name-status", mergeBase+"..."+branch)
	if err != nil {
		return nil, fmt.Errorf("diff name-status: %w", err)
	}

	// Get numstat (insertions/deletions per file)
	numstatOut, err := r.run("diff", "--numstat", mergeBase+"..."+branch)
	if err != nil {
		return nil, fmt.Errorf("diff numstat: %w", err)
	}

	// Parse name-status into ordered list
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

		// Renames: status is Rxxx, with old\tnew paths
		if strings.HasPrefix(status, "R") {
			fc.Status = "R"
			if len(parts) >= 3 {
				fc.OldPath = parts[1]
				fc.Path = parts[2]
			}
		} else {
			fc.Status = status[:1] // just first char (e.g. "M", "A", "D")
		}
		changes = append(changes, fc)
	}

	// Parse numstat and merge into changes by path
	numstatMap := make(map[string][2]int) // path -> [insertions, deletions]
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
		// Handle rename format: {old => new} or old => new
		if idx := strings.Index(path, " => "); idx >= 0 {
			// Use the new path (after =>)
			newPath := strings.TrimSpace(path[idx+4:])
			// Handle {old => new} in directory renames like dir/{old.go => new.go}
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

// DeleteRemoteBranch deletes a branch from a remote.
func (r *Runner) DeleteRemoteBranch(remote, name string) error {
	_, err := r.run("push", remote, "--delete", name)
	if err != nil {
		return fmt.Errorf("deleting remote branch %q from %q: %w", name, remote, err)
	}
	return nil
}

// BranchSHA returns the full SHA of a branch tip.
func (r *Runner) BranchSHA(name string) (string, error) {
	out, err := r.run("rev-parse", name)
	if err != nil {
		return "", fmt.Errorf("getting SHA for %q: %w", name, err)
	}
	return strings.TrimSpace(out), nil
}

func (r *Runner) branchInfo(ref string, isRemote bool, remote string) (Branch, error) {
	// Get commit info in one call
	format := "%H%n%an%n%s%n%ai"
	out, err := r.run("log", "--format="+format, "-1", ref)
	if err != nil {
		return Branch{}, fmt.Errorf("getting branch info for %q: %w", ref, err)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 4 {
		return Branch{}, fmt.Errorf("unexpected git log output for %q", ref)
	}

	sha := strings.TrimSpace(lines[0])
	author := strings.TrimSpace(lines[1])
	msg := strings.TrimSpace(lines[2])
	dateStr := strings.TrimSpace(lines[3])

	mergedAt, err := time.Parse("2006-01-02 15:04:05 -0700", dateStr)
	if err != nil {
		mergedAt = time.Now() // fallback
	}

	shortSHA := sha
	if len(sha) > 7 {
		shortSHA = sha[:7]
	}

	return Branch{
		Name:          ref,
		IsRemote:      isRemote,
		Remote:        remote,
		MergedAt:      mergedAt,
		Author:        author,
		LastCommitMsg: msg,
		ShortSHA:      shortSHA,
	}, nil
}

func (r *Runner) run(args ...string) (string, error) {
	return runGit(r.gitBin, r.repoDir, args...)
}

func runGit(bin, dir string, args ...string) (string, error) {
	cmd := exec.Command(bin, args...)
	if dir != "" {
		cmd.Dir = filepath.FromSlash(dir)
	}
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return output, fmt.Errorf("git %s: %s: %w", strings.Join(args, " "), output, err)
	}
	return output, nil
}

func isProtected(name string, protected []string) bool {
	for _, p := range protected {
		if p == name {
			return true
		}
		// Simple glob: "release/*" matches "release/v1.0"
		if strings.HasSuffix(p, "/*") {
			prefix := strings.TrimSuffix(p, "/*")
			if strings.HasPrefix(name, prefix+"/") {
				return true
			}
		}
	}
	return false
}
