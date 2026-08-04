package cmd

import (
	"fmt"
	"os"
)

func createDirIfNotExists(dirPath string) error {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}
	return nil
}
