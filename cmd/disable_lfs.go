package cmd

import (
	"fmt"

	"github.com/wayan/mergeexp/gitdir"
)

func disableLFS(wd *gitdir.Dir) error {
	for _, cfg := range []struct {
		name, value string
	}{
		{"lfs.fetchexclude", "*"},
		{"lfs.pushexclude", "*"},
		{"filter.lfs.process", ""},
		{"filter.lfs.smudge", "cat"},
		{"filter.lfs.clean", "cat"},
		{"filter.lfs.required", "false"},
	} {
		if err := wd.Command("git", "config", cfg.name, cfg.value).Run(); err != nil {
			return fmt.Errorf("command: 'git config %s %s' failed: %w", cfg.name, cfg.value, err)
		}
	}
	return nil
}
