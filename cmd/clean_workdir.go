package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wayan/mergeexp/gitdir"
)

// cleanWorkdir removes everything from the work dir and initializes git there again.
// The rr-cache (recorded conflict resolutions) is preserved.
func cleanWorkdir(workdir string) error {
	workdir, err := filepath.Abs(workdir)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(workdir)
	if err != nil {
		return fmt.Errorf("reading work dir: %w", err)
	}

	gd, err := gitdir.New(workdir)
	if err != nil {
		return err
	}

	if len(entries) > 0 {
		if err := checkWorkdirOwned(gd, workdir); err != nil {
			return err
		}
	}

	// backup of rr-cache is moved next to the work dir (same filesystem, so rename works)
	rrCache := filepath.Join(workdir, ".git", "rr-cache")
	var backupDir string
	if _, err := os.Stat(rrCache); err == nil {
		backupDir, err = os.MkdirTemp(filepath.Dir(workdir), filepath.Base(workdir)+"-rr-cache-")
		if err != nil {
			return fmt.Errorf("creating rr-cache backup dir: %w", err)
		}
		slog.Info("backing up rr-cache", "from", rrCache, "to", backupDir)
		if err := os.Rename(rrCache, filepath.Join(backupDir, "rr-cache")); err != nil {
			return fmt.Errorf("backing up rr-cache: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if err := clearWorkdir(workdir, entries); err != nil {
		return withBackupInfo(err, backupDir)
	}

	slog.Info("initializing git in work dir", "dir", workdir)
	if err := gd.GitInit(); err != nil {
		return withBackupInfo(err, backupDir)
	}

	if backupDir == "" {
		return nil
	}
	slog.Info("restoring rr-cache", "from", backupDir, "to", rrCache)
	if err := os.Rename(filepath.Join(backupDir, "rr-cache"), rrCache); err != nil {
		return withBackupInfo(fmt.Errorf("restoring rr-cache: %w", err), backupDir)
	}
	return os.Remove(backupDir)
}

// checkWorkdirOwned refuses to clean the dir which seems to be used outside of this script,
// i.e. it is not a git repo or there are other branches than experimental.
func checkWorkdirOwned(gd *gitdir.Dir, workdir string) error {
	if _, err := os.Stat(filepath.Join(workdir, ".git")); err != nil {
		return fmt.Errorf("work dir %s is not empty and is not a git repo, refusing to clean it: %w", workdir, err)
	}
	branches, err := cmdLines(gd.Command("git", "for-each-ref", "--format=%(refname:short)", "refs/heads/"))
	if err != nil {
		return err
	}
	for _, branch := range branches {
		if branch != Experimental {
			return fmt.Errorf("work dir %s contains branch %q (only %q expected), refusing to clean it", workdir, branch, Experimental)
		}
	}
	return nil
}

// clearWorkdir removes the content of the dir, not the dir itself (it may be a mount point)
func clearWorkdir(workdir string, entries []os.DirEntry) error {
	slog.Info("removing content of work dir", "dir", workdir)
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(workdir, entry.Name())); err != nil {
			return fmt.Errorf("clearing work dir: %w", err)
		}
	}
	return nil
}

func withBackupInfo(err error, backupDir string) error {
	if backupDir == "" {
		return err
	}
	return fmt.Errorf("%w (rr-cache backup left in %s)", err, backupDir)
}
