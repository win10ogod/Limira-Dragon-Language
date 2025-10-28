package commands

import (
	"fmt"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"retroterm/desktop/internal/config"
	"retroterm/desktop/internal/keys"
	"retroterm/desktop/internal/logging"
)

func newKeyCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "Manage RetroTerm identity keys",
	}

	cmd.AddCommand(newKeyGenerateCommand())
	cmd.AddCommand(newKeyShowCommand())
	cmd.AddCommand(newKeyBackupCommand())

	return cmd
}

func newKeyGenerateCommand() *cobra.Command {
	var passphrase string

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a new encrypted identity profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			logger, err := logging.NewLogger(cfg.LogLevel)
			if err != nil {
				return err
			}
			defer logger.Sync() //nolint:errcheck

			manager := keys.NewManager(cfg.DataDir)
			profile, err := manager.Generate(passphrase)
			if err != nil {
				return err
			}

			logger.Info("profile created", zap.String("id", profile.ID.String()))
			return nil
		},
	}

	cmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "Passphrase to secure the profile (required)")
	cmd.MarkFlagRequired("passphrase") //nolint:errcheck

	return cmd
}

func newKeyShowCommand() *cobra.Command {
	var passphrase string

	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show information about the active profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			manager := keys.NewManager(cfg.DataDir)

			if passphrase == "" {
				data, err := manager.ExportString()
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), data)
				return nil
			}

			profile, err := manager.Load(passphrase)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Profile ID: %s\n", profile.ID)
			peerID, err := peer.IDFromPrivateKey(profile.IdentityKey)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Peer ID: %s\n", peerID.String())
			return nil
		},
	}

	cmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "Passphrase to decrypt the profile")

	return cmd
}

func newKeyBackupCommand() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Export the encrypted profile to a backup location",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if output == "" {
				return fmt.Errorf("output path is required")
			}

			manager := keys.NewManager(cfg.DataDir)
			return manager.Export(output)
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Destination path for the encrypted backup (required)")
	cmd.MarkFlagRequired("output") //nolint:errcheck

	return cmd
}
