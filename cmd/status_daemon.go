package cmd

import (
	"github.com/MuhametSmaili/hetki/internal/backend/tmux/statusobserver"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(newStatusDaemonCommand())
}

func newStatusDaemonCommand() *cobra.Command {
	return &cobra.Command{
		Use:    statusobserver.DaemonCommand + " server descriptor",
		Hidden: true,
		Args:   cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return statusobserver.ServeDaemon(cmd.Context(), args[0], args[1])
		},
	}
}
