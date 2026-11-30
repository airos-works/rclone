//go:build haiku

// Package nfsmount implements mounting functionality using serve nfs command
package nfsmount

import (
	"errors"

	"github.com/rclone/rclone/cmd"
	"github.com/spf13/cobra"
)

func init() {
	cmd.Root.AddCommand(&cobra.Command{
		Use:                "nfsmount remote:path /path/to/mountpoint",
		Short:              `Mount the remote as file system on a mountpoint (not supported on Haiku).`,
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(command *cobra.Command, args []string) error {
			return errors.New("nfsmount is not supported on Haiku")
		},
	})
}
