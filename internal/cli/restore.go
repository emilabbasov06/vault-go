package cli

import (
	"fmt"
	"vault-go/internal/manifest"

	"github.com/spf13/cobra"
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "short description for restore",
	Long:  "long description for restore",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("didn't provide version of snapshot")
		}

		snapshot := args[0]
		manifest, err := manifest.LoadManifest(snapshot)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}
