package cli

import (
	"fmt"
	"vault-go/internal/restore"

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

		destination, err := cmd.Flags().GetString("destination")
		if err != nil {
			return err
		}

		if err := restore.RestoreBackup(args[0], destination); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	restoreCmd.Flags().String("destination", "restored-project", "folder to restore your backuped project into")
	rootCmd.AddCommand(restoreCmd)
}
