//go:build haiku

package mount

import (
	"errors"

	"github.com/rclone/rclone/cmd"
	"github.com/spf13/cobra"
)

func init() {
	cmd.Root.AddCommand(&cobra.Command{
		Use:                "mount remote:path /path/to/mountpoint",
		Short:              `Mount the remote as file system on a mountpoint (not supported on Haiku).`,
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(command *cobra.Command, args []string) error {
			return errors.New("mount is not supported on Haiku")
		},
	})
}
