package cmd

import (
	"fmt"

	"log/slog"

	"github.com/wayan/mergeexp/gitdir"
)

type remotePush struct {
	repo, refspec string
	force         bool
}

func newPush(repo, refspec string) remotePush {
	return remotePush{repo: repo, refspec: refspec}
}

func newForcePush(repo, refspec string) remotePush {
	return remotePush{repo: repo, refspec: refspec, force: true}
}

func executePushes(gd *gitdir.Dir, pushList []remotePush, dryRun bool) error {
	for _, p := range pushList {
		if dryRun {
			slog.Info("dry-run: git push", "repo", p.repo, "refspec", p.refspec, "force", p.force)
			continue
		}
		args := []string{"push"}
		if p.force {
			args = append(args, "-f")
		}
		args = append(args, p.repo, p.refspec)
		if err := gd.Command("git", args...).Run(); err != nil {
			return fmt.Errorf("git push %s %s: %w", p.repo, p.refspec, err)
		}
	}
	return nil
}
