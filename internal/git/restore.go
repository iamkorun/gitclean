package git

import "fmt"

// RestoreLocalBranch recreates a local branch at the given SHA.
func (r *Runner) RestoreLocalBranch(name, sha string) error {
	_, err := r.run("branch", name, sha)
	if err != nil {
		return fmt.Errorf("restoring local branch %q at %s: %w", name, sha, err)
	}
	return nil
}

// RestoreRemoteBranch pushes a SHA to recreate a remote branch.
func (r *Runner) RestoreRemoteBranch(remote, name, sha string) error {
	ref := fmt.Sprintf("%s:refs/heads/%s", sha, name)
	_, err := r.run("push", remote, ref)
	if err != nil {
		return fmt.Errorf("restoring remote branch %q on %q: %w", name, remote, err)
	}
	return nil
}
