package cmd

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"log/slog"

	"github.com/urfave/cli/v3"
	"github.com/wayan/mergeexp/git"
	"github.com/wayan/mergeexp/gitdir"
	"github.com/wayan/oc-mergexp-gl/cmd/flags"
)

var mergeReqRe = regexp.MustCompile(`See merge request ((\w+/.*?)!(\d+))`)

// deployHotfixReleaseMessage creates new empty commit with changes from previous release
func deployHotfixReleaseMessage(gd *gitdir.Dir, newRelease, prevRelease, newTag string) (string, error) {
	mergeSHAs, err := cmdLines(gd.Command("git", "rev-list", "--merges", prevRelease+".."+newRelease))
	if err != nil {
		return "", err
	}
	if mergeSHAs == nil {
		return "", nil
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Release %s\n\nChangelog:\n", newTag)
	for _, sha := range mergeSHAs {
		// for every sha I use second parent (commit message) subject
		topicSHA, err := cmdLine(gd.Command("git", "rev-parse", "--short", sha+"^2"))
		if err != nil {
			return "", err
		}

		subject, err := cmdLine(gd.Command("git", "show", "-s", "--format=%s", sha+"^2"))
		if err != nil {
			return "", err
		}

		mergeBody, err := gd.Command("git", "show", "-s", "--format=%B", sha).Output()
		if err != nil {
			return "", err
		}

		if line := deployHotfixReleaseMessageLine(topicSHA, subject, string(mergeBody)); line != "" {
			fmt.Fprintln(&sb, line)
		}
	}

	return sb.String(), nil
}

func deployHotfixReleaseMessageLine(sha, subject, mergeBody string) string {
	if matches := mergeReqRe.FindStringSubmatch(mergeBody); matches != nil {
		const baseUrl = "https://gitlab.services.itc.st.sk"
		//	* 28e6b06f4 OMCTR-14357: HOTFIX - zakládání GP do PK - xml set [b2btmcz/gts-ocp!35] https://gitlab.services.itc.st.sk/b2btmcz/gts-ocp/-/merge_requests/35
		url := fmt.Sprintf("%s/%s/-/merge_requests/%s", baseUrl, matches[2], matches[3])
		return fmt.Sprintf("* %s %s [%s] %s", sha, subject, matches[1], url)
	}
	// without merge request
	return fmt.Sprintf("* %s %s", sha, subject)
}

func ActionDeployHotfix(ctx context.Context, cmd *cli.Command) error {
	workdir := cmd.String(flags.Workdir)
	if workdir == "" {
		return fmt.Errorf("no workdir set to build the branches")
	}
	if err := createDirIfNotExists(workdir); err != nil {
		return err
	}
	gd, err := gitdir.New(workdir)
	if err != nil {
		return err
	}

	slog.Info("entering work dir", "dir", workdir)
	if err := gd.GitInit(); err != nil {
		return err
	}

	targetURL := cmd.String(flags.TargetRepoURL)
	productionBranch := cmd.String(flags.ProductionBranch)
	developBranch := cmd.String(flags.DevelopBranch)
	productionURL := cmd.String(flags.ProductionURL)

	masterSHA, err := fetchRef(gd, targetURL, Master)
	if err != nil {
		return err
	}

	type remotePush struct{ repo, refspec string }
	var pushList []remotePush

	newMasterSHA, newTag, err := buildMaster(gd, targetURL, masterSHA)
	if err != nil {
		return err
	}

	if newMasterSHA != masterSHA {
		pushList = append(pushList, remotePush{targetURL, newMasterSHA + ":refs/heads/" + Master}, remotePush{targetURL, newMasterSHA + ":refs/tags/" + newTag})
	}

	// harmonization of develop branch, merging second parent of the original masterSHA
	// works for OCP only
	if developBranch != "" {
		developSHA, newDevelopSHA, err := buildDevelop(gd, targetURL, masterSHA, developBranch)
		if err != nil {
			return err
		}
		if newDevelopSHA != developSHA {
			pushList = append(pushList, remotePush{targetURL, newDevelopSHA + ":refs/heads/" + developBranch})
		}
	}

	// pushing to production branch for deploy
	// OCP pushes to targetURL productionBranch
	// Cow pushes to productionURL (different from targetURL)
	if productionURL != "" {
		// cow we push to production tag + branch
		pushList = append(pushList, remotePush{productionURL, newMasterSHA + ":refs/heads/" + productionBranch},
			remotePush{productionURL, newMasterSHA + ":refs/tags/" + newTag},
		)
	} else {
		// ocp - tags pushed above if master was bumped
		pushList = append(pushList, remotePush{targetURL, newMasterSHA + ":refs/heads/" + productionBranch})
	}

	// pushing
	dryRun := cmd.Bool(flags.DryRun)
	for _, p := range pushList {
		if dryRun {
			slog.Info("dry-run: git push", "repo", p.repo, "refspec", p.refspec)
			continue
		}
		if err := gd.Command("git", "push", p.repo, p.refspec).Run(); err != nil {
			return fmt.Errorf("git push %s %s: %w", p.repo, p.refspec, err)
		}
	}

	return nil
}

func buildMaster(gd *gitdir.Dir, targetURL, masterSHA string) (newMasterSHA, newTag string, err error) {
	var tag *git.VersionTag

	if tag, err = git.HighestVersionTag(gd, targetURL); err != nil {
		return
	}
	if tag == nil {
		err = errors.New("missing highest tag")
		return
	}

	if tag.SHA == masterSHA {
		slog.Info("master was already tagged by the highest version", "tag", tag.String())
		return masterSHA, tag.String(), nil
	}

	// local master
	if err = gd.Command("git", "checkout", "-q", "-B", Master, masterSHA).Run(); err != nil {
		return
	}

	prevRelease := tag.String()
	tag.Patch++
	newTag = tag.String()
	var msg string
	if msg, err = deployHotfixReleaseMessage(gd, masterSHA, prevRelease, newTag); err != nil {
		return
	}

	// create summary empty release commit
	if err = gd.Command("git", "commit", "-m", msg, "--allow-empty").Run(); err != nil {
		return
	}

	// new master SHA
	newMasterSHA, err = cmdLine(gd.Command("git", "rev-parse", "HEAD"))
	if err != nil {
		return
	}

	slog.Info("tagging master with new version", "tag", newTag)
	return
}

func buildDevelop(gd *gitdir.Dir, targetURL, masterSHA, developBranch string) (developSHA, newDevelopSHA string, err error) {
	if developSHA, err = fetchRef(gd, targetURL, developBranch); err != nil {
		return
	}

	// merging topics
	var mergeSHAs []string
	if mergeSHAs, err = cmdLines(gd.Command("git", "rev-list", "--merges", developSHA+".."+masterSHA)); err != nil {
		return
	}
	if mergeSHAs == nil {
		// nothing to merge
		newDevelopSHA = developSHA
		return
	}

	// starting local branch
	if err = gd.Command("git", "checkout", "-q", "-B", developBranch, developSHA).Run(); err != nil {
		return
	}

	for _, sha := range mergeSHAs {
		// for every sha I merge second parent, but I use complete merge message
		var mergeBody []byte
		if mergeBody, err = gd.Command("git", "show", "-s", "--format=%B", sha).Output(); err != nil {
			return
		}

		if err = gd.Command("git", "merge", "--no-ff", "-m", string(mergeBody), sha+"^2").Run(); err != nil {
			return
		}

	}

	newDevelopSHA, err = cmdLine(gd.Command("git", "rev-parse", "HEAD"))
	return
}
