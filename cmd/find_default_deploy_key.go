package cmd

import (
	"os"
	"path/filepath"
)

// returns path of default deployment key
func findDefaultDeployKey() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	path := filepath.Join(homeDir, ".ssh", OCPDeploymentKeyName)
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}
