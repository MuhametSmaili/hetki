package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/MuhametSmaili/hetki/internal/backend"
	"github.com/MuhametSmaili/hetki/internal/backend/tmux"
	"github.com/MuhametSmaili/hetki/internal/backend/tmux/statusobserver"
	"github.com/MuhametSmaili/hetki/internal/buildinfo"
	"github.com/spf13/cobra"
)

// detectBackend opens the tmux backend with status tracking. Tests replace it
// with a stub.
var detectBackend = func() (backend.Backend, error) {
	b, err := tmux.NewBackend()
	if err != nil {
		return nil, err
	}

	return statusobserver.Backend{TmuxBackend: b}, nil
}

var rootCmd = &cobra.Command{
	Use:           "hetki",
	Short:         "Manage tmux sessions and saved workspaces",
	SilenceUsage:  true,
	SilenceErrors: true,
	Args:          cobra.NoArgs,
	RunE:          runBareHetki,
	Long: `Manage tmux sessions and saved workspaces.

Run hetki in a terminal to open the interactive picker.
Save tmux sessions as YAML workspaces and start them again.`,
	Example: "  hetki\n  hetki start work\n  hetki save --file ./work.yaml",
	Version: buildinfo.Version(),
}

func init() {
	rootCmd.Flags().BoolP("version", "V", false, "Show version information")
	rootCmd.SetVersionTemplate(fmt.Sprintf("hetki version %s\ncommit: %s\nbuilt: %s\n", buildinfo.Version(), buildinfo.Commit(), buildinfo.Date()))
}

func commandSignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// Execute runs the root command until it finishes or is interrupted, and
// returns the reported error.
func Execute(ctx context.Context) error {
	ctx, stop := commandSignalContext(ctx)
	defer stop()

	err := rootCmd.ExecuteContext(ctx)
	reportCommandError(ctx, err)
	return err
}
