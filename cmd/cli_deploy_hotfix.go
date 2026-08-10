package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
	"github.com/wayan/oc-mergexp-gl/cmd/flags"
)

func (s System) CliDeployHotfix() (*cli.Command, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("getting home directory: %w", err)
	}

	// building flags
	varPrefix := ocpCowValue(s, "OCP_DEPLOYHOTFIX_", "COW_DEPLOYHOTFIX_")
	serviceName := ocpCowValue(s, "ocp-deployhotfix-gl", "cow-deployhotfix-gl")
	flgs := []cli.Flag{
		&cli.BoolFlag{
			Name:  flags.DryRun,
			Usage: "print push commands instead of executing them",
		},
		&cli.StringFlag{
			Name:    flags.Workdir,
			Usage:   "The directory with git repo where the actions are run",
			Value:   filepath.Join(homeDir, ocpCowValue(s, ".ocp-deployhotfix", ".cow-deployhotfix")),
			Sources: cli.EnvVars(varPrefix + "DIR"),
		},
		&cli.StringFlag{
			Name:    flags.TargetRepoURL,
			Usage:   "URL of the target GitLab repo",
			Value:   ocpCowValue(s, OCPTargetRepoURL, CowTargetRepoURL),
			Sources: cli.EnvVars(varPrefix + "GITLAB_SSHURL"),
		},
		&cli.StringFlag{
			Name:    flags.ProductionBranch,
			Usage:   "branch on remote repo to push to",
			Value:   ocpCowValue(s, OCPProductionBranch, CowProductionBranch),
			Sources: cli.EnvVars(varPrefix + "PRODUCTION_BRANCH"),
		},
	}
	if s == Cow {
		flgs = append(flgs,
			&cli.StringFlag{
				Name:    flags.ProductionURL,
				Usage:   "SSH URL to production environment",
				Value:   CowProdURL,
				Sources: cli.EnvVars(varPrefix + "PRODUCTION_URL"),
			},
		)
	}
	if s == OCP {
		flgs = append(flgs,
			&cli.StringFlag{
				Name:    flags.DevelopBranch,
				Usage:   "branch to which missing topic branches from master are merged",
				Value:   Develop,
				Sources: cli.EnvVars(varPrefix + "DEVELOP_BRANCH"),
			},
		)
	}

	return &cli.Command{
		Version:        Version,
		Name:           serviceName,
		Usage:          "bumping up the version tag and pushing the master branch from GitLab to production",
		Flags:          flgs,
		Action:         ActionDeployHotfix,
	}, nil
}
