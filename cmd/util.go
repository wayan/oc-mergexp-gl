package cmd

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/wayan/mergeexp/gitdir"
)

// cmdLines runs cmd and returns its output split into non-empty lines.
// The command string is included in any error message.
func cmdLines(cmd *exec.Cmd) ([]string, error) {
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", cmd.String(), err)
	}
	raw := strings.TrimSpace(string(out))
	if raw == "" {
		return nil, nil
	}
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, "\r")
	}
	return lines, nil
}

// remoteSHA returns the commit SHA for the given ref (branch or tag) at the remote repo URL.
func remoteSHA(gd *gitdir.Dir, url, ref string) (string, error) {
	line, err := cmdLine(gd.Command("git", "ls-remote", url, ref))
	if err != nil {
		return "", err
	}
	sha, _, found := strings.Cut(line, "\t")
	if !found {
		return "", fmt.Errorf("git ls-remote %s %s: unexpected output: %q", url, ref, line)
	}
	return sha, nil
}

// remoteSHAOptional returns the SHA for the given ref at the remote URL,
// or "", nil if the ref does not exist.
func remoteSHAOptional(gd *gitdir.Dir, url, ref string) (string, error) {
	lines, err := cmdLines(gd.Command("git", "ls-remote", url, ref))
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "", nil
	}
	sha, _, found := strings.Cut(lines[0], "\t")
	if !found {
		return "", fmt.Errorf("git ls-remote %s %s: unexpected output: %q", url, ref, lines[0])
	}
	return sha, nil
}

// fetchRef resolves the SHA for the given ref at the remote URL and fetches it locally.
// Returns the resolved SHA.
func fetchRef(gd *gitdir.Dir, url, ref string) (string, error) {
	sha, err := remoteSHA(gd, url, ref)
	if err != nil {
		return "", err
	}
	if err := fetchSHA(gd, url, sha); err != nil {
		return "", err
	}
	return sha, nil
}

func fetchSHA(wd *gitdir.Dir, sshURL, sha string) error {
	if wd.ShaExists(sha) {
		// already exists
		return nil
	}
	if err := wd.Command("git", "fetch", sshURL, sha).Run(); err != nil {
		return fmt.Errorf("fetching %q %q: %w", sshURL, sha, err)
	}
	if !wd.ShaExists(sha) {
		return fmt.Errorf("SHA not available after fetch")
	}
	return nil
}

// cmdLine runs cmd and returns its first output line (trimmed).
// Returns an error if the command fails or produces no output.
// The command string is included in any error message.
func cmdLine(cmd *exec.Cmd) (string, error) {
	lines, err := cmdLines(cmd)
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("%s: no output", cmd.String())
	}
	return lines[0], nil
}
