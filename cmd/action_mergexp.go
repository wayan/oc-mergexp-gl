package cmd

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"os"
	"slices"

	"log/slog"

	"github.com/go-resty/resty/v2"
	"github.com/urfave/cli/v3"
	"github.com/wayan/mergeexp/gitdir"
	"github.com/wayan/mergeexp/gitlab"
	"github.com/wayan/mergeexp/merger"
	"github.com/wayan/oc-mergexp-gl/cmd/flags"
)

func buildResty(cmd *cli.Command) *resty.Client {
	return resty.New().
		SetBaseURL(cmd.String(flags.GitLabAPIURL)).
		SetHeader("PRIVATE-TOKEN", cmd.String(flags.PrivateToken)).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
}

func ActionMergexp(ctx context.Context, cmd *cli.Command) error {
	workdir := cmd.String(flags.Workdir)
	if workdir == "" {
		return fmt.Errorf("no workdir set to build the branches")
	}
	if err := createDirIfNotExists(workdir); err != nil {
		return err
	}
	privateToken := cmd.String(flags.PrivateToken)
	if privateToken == "" {
		return errors.New("no private token for access to GitLab REST API")
	}
	deployKey := cmd.String(flags.DeployKey)
	if _, err := os.Stat(deployKey); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("file %s with deployment key does not exist, either create it or set different name (see deploy-key option)", deployKey)
	}

	gd, err := gitdir.New(workdir)
	if err != nil {
		return err
	}

	slog.Info("entering work dir", "dir", workdir)
	if err := gd.GitInit(); err != nil {
		return err
	}

	rc := buildResty(cmd)

	gc := gitlab.NewClient(rc)
	targetProjectID := cmd.Int(flags.TargetProjectID)
	mrs, err := gc.MergeRequests(ctx, targetProjectID)
	if err != nil {
		return err
	}

	if idsToSkip := cmd.IntSlice(flags.SkipMergeRequests); len(idsToSkip) > 0 {
		slog.Info("skipping", "idsToSkip", idsToSkip)
		mrs = slices.DeleteFunc(mrs, func(mr gitlab.MergeRequest) bool {
			return slices.Contains(idsToSkip, mr.ID)
		})
	}

	slog.Info("Merging pull requests")
	startBranch := cmd.String(flags.StartBranch)
	sha, err := gc.BranchSHA(ctx, targetProjectID, startBranch)
	if err != nil {
		return err
	}

	sshURL, err := gc.ProjectSSHUrl(ctx, targetProjectID)
	if err != nil {
		return err
	}

	// gdFetch is working dir with deploy key set
	// GIT_SSH_COMMAND must be at the end of the settings
	// when run go run the GIT_SSH_COMMAND is already set as GIT_SSH_COMMAND=ssh -o ControlMaster=no -o BatchMode=yes
	gdFetch, err := gitdir.New(workdir)
	if err != nil {
		return fmt.Errorf("creating fetch workdir: %w", err)
	}
	gdFetch.Env = append(os.Environ(), "GIT_SSH_COMMAND=ssh -o ControlMaster=no -o BatchMode=yes -o IdentitiesOnly=yes -i "+deployKey)
	if err := fetchSHA(gdFetch, sshURL, sha); err != nil {
		return err
	}

	if err := gd.StartExperimentalBranch(Experimental, sha); err != nil {
		return err
	}

	mergeRefs := make([]merger.MergeRef, 0, len(mrs))
	for _, mr := range mrs {
		if err := FetchMergeRequest(ctx, gc, gdFetch, mr); err != nil {
			return fmt.Errorf("fetching merge request %d %s failed: %w", mr.ID, mr.Title, err)
		}
		mergeRefs = append(mergeRefs, mr.MergeRef())
	}

	m := merger.New(gd)
	if err := m.MergeBranches(mergeRefs); err != nil {
		return fmt.Errorf("merge branches: %w", err)
	}

	// trying to fetch of the last experimental for creation of final commit
	shaExp, err := gc.BranchSHA(ctx, targetProjectID, Experimental)
	if err != nil {
		return err
	}
	if shaExp != "" {
		if err := fetchSHA(gd, sshURL, shaExp); err != nil {
			return err
		}
	}

	if err := MergexpFinalCommit(gd, shaExp); err != nil {
		return fmt.Errorf("final commit: %w", err)
	}

	if cmd.Bool(flags.NoDeploy) {
		slog.Info("Skipping deployment")
		return nil
	}

	// branch MUST be force pushed
	slog.Info("push to GitLab", "url", sshURL)
	if err := gd.Command("git", "push", "-f", sshURL, Experimental).Run(); err != nil {
		return fmt.Errorf("push to GitLab failed: %w", err)
	}

	if test1URL := cmd.String(flags.Test1URL); test1URL != "" {
		if err := gd.Command("git", "push", "-f", test1URL, Experimental+":"+Demo).Run(); err != nil {
			return fmt.Errorf("push to TEST1 environment failed: %w", err)
		}
	}

	return nil
}
