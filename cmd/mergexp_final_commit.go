package cmd

import (
	"fmt"

	"github.com/wayan/mergeexp/gitdir"
)

func MergexpFinalCommit(wd *gitdir.Dir, shaExp string) error {
	var commitsNotIncluded string

	// test if remote branch exists
	if shaExp != "" {
		// remote branch (experimental) exists
		out, err := wd.Command("git", "log", "--format=%h %ad %an%n     %s", "--no-merges", shaExp+"..").Output()
		if err != nil {
			return err
		}
		commitsNotIncluded = string(out)
	} else {
		commitsNotIncluded = fmt.Sprintf("Differential commits cannot be found, %q does not exist so far", Experimental)
	}

	out, err := wd.Command("git", "log", "--oneline", "--first-parent", shaExp+"..").Output()
	if err != nil {
		return err
	}

	// OCP specific :-(
	message := "Experimental merge NOTESTS\n\n" + string(out) + "\n\n" +
		fmt.Sprintf("Commit(s) included in this merge not present in last %q branch:\n\n", Experimental) +
		commitsNotIncluded

	return wd.Command("git", "commit", "--allow-empty", "--message", message).Run()
}
