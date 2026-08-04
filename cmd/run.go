package cmd

import (
	"context"
	"os"

	"log/slog"

	"github.com/urfave/cli/v3"
)

func Run(cmd *cli.Command, err error) {
	if err != nil {
		slog.Error("building cli failed", "error", err, "exitCode", 1)
		os.Exit(1)
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.Error(err.Error(), "exitCode", 1)
		os.Exit(1)
	}
}
